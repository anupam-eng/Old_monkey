#!/usr/bin/env python3
"""
OLD-MONKEY MCP Server 

 OLD-MONKEY MCP 。
：
1. python main.py
2. python -m old_monkey_mcp_server
3. old-monkey-mcp-server ()
"""

import argparse
import asyncio
import os
import sys
from pathlib import Path


def setup_environment():
    """"""
    #  Python 
    current_dir = Path(__file__).parent.absolute()
    if str(current_dir) not in sys.path:
        sys.path.insert(0, str(current_dir))


def check_dependencies():
    """"""
    try:
        import mcp
        import requests

        return True
    except ImportError as e:
        print(f": {e}")
        print(": pip install -r requirements.txt")
        return False


def check_environment_variables():
    """"""
    base_url = os.getenv("OLD_MONKEY_BASE_URL")
    api_key = os.getenv("OLD_MONKEY_API_KEY")

    print("=== OLD-MONKEY MCP Server  ===")
    print(f"Base URL: {base_url or 'http://localhost:8080/api/v1 ()'}")
    print(f"API Key: {'' if api_key else ' ()'}")

    if not base_url:
        print(":  OLD_MONKEY_BASE_URL ")

    if not api_key:
        print(":  OLD_MONKEY_API_KEY ")

    print("=" * 40)
    return True


def parse_arguments():
    """"""
    parser = argparse.ArgumentParser(
        description="OLD-MONKEY MCP Server - Model Context Protocol server for OLD-MONKEY API",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
:
  python main.py                    # 
  python main.py --check-only       # ，
  python main.py --verbose          # 
  
:
  OLD_MONKEY_BASE_URL    OLD-MONKEY API  URL (: http://localhost:8080/api/v1)
  OLD_MONKEY_API_KEY     OLD-MONKEY API 
        """,
    )

    parser.add_argument(
        "--check-only", action="store_true", help="，"
    )

    parser.add_argument("--verbose", "-v", action="store_true", help="")

    parser.add_argument(
        "--version", action="version", version="OLD-MONKEY MCP Server 1.0.0"
    )

    return parser.parse_args()


async def main():
    """"""
    args = parse_arguments()

    # 
    setup_environment()

    # 
    if not check_dependencies():
        sys.exit(1)

    # 
    check_environment_variables()

    # ，
    if args.check_only:
        print("。")
        return

    # 
    if args.verbose:
        import logging

        logging.basicConfig(level=logging.DEBUG)
        print("")

    try:
        print(" OLD-MONKEY MCP Server...")

        # 
        from old_monkey_mcp_server import run

        await run()

    except ImportError as e:
        print(f": {e}")
        print("")
        sys.exit(1)
    except KeyboardInterrupt:
        print("\n")
    except Exception as e:
        print(f": {e}")
        if args.verbose:
            import traceback

            traceback.print_exc()
        sys.exit(1)


def sync_main():
    """， entry_points"""
    asyncio.run(main())


if __name__ == "__main__":
    asyncio.run(main())
