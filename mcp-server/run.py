#!/usr/bin/env python3
"""
OLD-MONKEY MCP Server 

，。
， main.py
"""

import os
import sys
from pathlib import Path


def main():
    """"""
    #  Python 
    current_dir = Path(__file__).parent.absolute()
    if str(current_dir) not in sys.path:
        sys.path.insert(0, str(current_dir))

    # 
    base_url = os.getenv("OLD_MONKEY_BASE_URL", "http://localhost:8080/api/v1")
    api_key = os.getenv("OLD_MONKEY_API_KEY", "")

    print("OLD-MONKEY MCP Server")
    print(f"Base URL: {base_url}")
    print(f"API Key: {'' if api_key else ''}")
    print("-" * 40)

    try:
        # 
        from main import sync_main

        sync_main()
    except ImportError:
        print(": ")
        print(": pip install -r requirements.txt")
        sys.exit(1)
    except KeyboardInterrupt:
        print("\n")
    except Exception as e:
        print(f": {e}")
        sys.exit(1)


if __name__ == "__main__":
    main()
