"""
DOTS OCR Backend implementation using the DOTS.LLM model.

DOTS OCR is a powerful VLM-based OCR that supports multilingual document parsing.
It can be accessed via:
1. Replicate API (cloud)
2. Local HuggingFace transformers
3. vLLM deployment
"""

import io
import logging
import os
from abc import ABC
from typing import Union

from openai import OpenAI
from PIL import Image

from docreader.parser.ocr_engine import OCRBackend
from docreader.utils import endecode

logger = logging.getLogger(__name__)


class DOTSOCRBackend(OCRBackend):
    """DOTS OCR backend implementation using OpenAI-compatible API"""

    def __init__(self):
        """Initialize DOTS OCR backend

        Configuration via environment variables:
        - DOTS_OCR_API_BASE_URL: Base URL for the DOTS OCR API (default: Replicate)
        - DOTS_OCR_API_KEY: API key for authentication
        - DOTS_OCR_MODEL: Model name (default: dotsocr/dots.llm)
        """
        # Load configuration from environment variables
        self.base_url = os.getenv(
            "DOTS_OCR_API_BASE_URL", "https://api.replicate.com/v1"
        )
        self.api_key = os.getenv("DOTS_OCR_API_KEY", "")
        self.model = os.getenv("DOTS_OCR_MODEL", "dotsocr/dots.llm")
        self.timeout = int(os.getenv("DOTS_OCR_TIMEOUT", "60"))

        if not self.api_key:
            logger.warning(
                "DOTS_OCR_API_KEY is not set. DOTS OCR may not work properly."
            )

        # Initialize OpenAI-compatible client
        self.client = OpenAI(
            api_key=self.api_key, base_url=self.base_url, timeout=self.timeout
        )

        self.temperature = 0.0
        self.max_tokens = 16000

        # OCR prompt for text extraction
        self.prompt = """Extract all text content from this document image.

Instructions:
1. Extract text in natural reading order (top to bottom, left to right)
2. Preserve the original document structure
3. Convert tables to Markdown table format
4. Convert mathematical formulas to LaTeX format using $$formula$$
5. Ignore decorative images, only extract meaningful text
6. Keep paragraphs and sections properly separated

Output only the extracted text content, no additional commentary."""

        logger.info(
            f"DOTS OCR backend initialized with model: {self.model}, "
            f"base_url: {self.base_url}"
        )

    def predict(self, image: Union[str, bytes, Image.Image]) -> str:
        """Extract text from an image using DOTS OCR

        Args:
            image: Image file path, bytes, or PIL Image object

        Returns:
            Extracted text
        """
        if not self.api_key:
            logger.error("DOTS OCR API key is not configured")
            return ""

        try:
            # Encode image to base64 format
            img_base64 = endecode.decode_image(image)
            if not img_base64:
                logger.error("Failed to encode image to base64")
                return ""

            # Call DOTS OCR API using OpenAI-compatible format
            logger.info(f"Calling DOTS OCR API with model: {self.model}")
            response = self.client.chat.completions.create(
                model=self.model,
                messages=[
                    {
                        "role": "user",
                        "content": [
                            {
                                "type": "image_url",
                                "image_url": {
                                    "url": f"data:image/png;base64,{img_base64}"
                                },
                            },
                            {
                                "type": "text",
                                "text": self.prompt,
                            },
                        ],
                    }
                ],
                temperature=self.temperature,
                max_tokens=self.max_tokens,
            )

            result = response.choices[0].message.content or ""
            logger.info(f"DOTS OCR extracted {len(result)} characters")
            return result

        except Exception as e:
            logger.error(f"DOTS OCR prediction error: {str(e)}")
            return ""


class DOTSLocalBackend(OCRBackend):
    """DOTS OCR backend using local HuggingFace transformers"""

    def __init__(self):
        """Initialize DOTS OCR with local transformers model"""
        self.model = None
        self.processor = None
        self.model_name = os.getenv("DOTS_OCR_LOCAL_MODEL", "dotsocr/dots.llm")
        self.device = os.getenv("DOTS_OCR_DEVICE", "cpu")

        try:
            from transformers import AutoModelForVision2Seq, AutoProcessor

            logger.info(f"Loading DOTS OCR model: {self.model_name}")
            self.processor = AutoProcessor.from_pretrained(self.model_name)
            self.model = AutoModelForVision2Seq.from_pretrained(
                self.model_name, device_map=self.device
            )
            logger.info("DOTS OCR local model loaded successfully")
        except ImportError:
            logger.error(
                "transformers library not available. "
                "Install with: pip install transformers"
            )
        except Exception as e:
            logger.error(f"Failed to load DOTS OCR local model: {str(e)}")

    def predict(self, image: Union[str, bytes, Image.Image]) -> str:
        """Extract text from an image using local DOTS OCR model

        Args:
            image: Image file path, bytes, or PIL Image object

        Returns:
            Extracted text
        """
        if self.model is None or self.processor is None:
            logger.error("DOTS OCR local model not initialized")
            return ""

        try:
            # Convert to PIL Image if needed
            if isinstance(image, str):
                pil_image = Image.open(image)
            elif isinstance(image, bytes):
                pil_image = Image.open(io.BytesIO(image))
            elif isinstance(image, Image.Image):
                pil_image = image
            else:
                logger.error(f"Unsupported image type: {type(image)}")
                return ""

            # Ensure RGB format
            if pil_image.mode != "RGB":
                pil_image = pil_image.convert("RGB")

            # Process with transformers
            prompt = "Extract all text from this document image."
            inputs = self.processor(images=pil_image, text=prompt, return_tensors="pt")
            inputs = inputs.to(self.device)

            # Generate text
            outputs = self.model.generate(**inputs, max_new_tokens=4096)
            result = self.processor.decode(outputs[0], skip_special_tokens=True)

            logger.info(f"DOTS OCR local extracted {len(result)} characters")
            return result

        except Exception as e:
            logger.error(f"DOTS OCR local prediction error: {str(e)}")
            return ""
