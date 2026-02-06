#!/usr/bin/env python3
"""
OLD-MONKEY MCP Server 
"""

import asyncio
import os
import sys


def check_environment():
    """"""
    base_url = os.getenv("OLD_MONKEY_BASE_URL")
    api_key = os.getenv("OLD_MONKEY_API_KEY")

    if not base_url:
        print(
            ": OLD_MONKEY_BASE_URL ，: http://localhost:8080/api/v1"
        )

    if not api_key:
        print(": OLD_MONKEY_API_KEY ")

    print(f"OLD-MONKEY Base URL: {base_url or 'http://localhost:8080/api/v1'}")
    print(f"API Key: {'' if api_key else ''}")


def main():
    """"""
    print(" OLD-MONKEY MCP Server...")
    check_environment()

    try:
        from old_monkey_mcp_server import run

        asyncio.run(run())
    except ImportError as e:
        print(f": {e}")
        print(": pip install -r requirements.txt")
        sys.exit(1)
    except KeyboardInterrupt:
        print("\n")
    except Exception as e:
        print(f": {e}")
        sys.exit(1)


if __name__ == "__main__":
    main()
