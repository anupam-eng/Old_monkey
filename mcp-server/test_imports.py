#!/usr/bin/env python3
"""
 MCP 
"""

try:
    import mcp.types as types

    print("✓ mcp.types ")
except ImportError as e:
    print(f"✗ mcp.types : {e}")

try:
    from mcp.server import NotificationOptions, Server

    print("✓ mcp.server ")
except ImportError as e:
    print(f"✗ mcp.server : {e}")

try:
    import mcp.server.stdio

    print("✓ mcp.server.stdio ")
except ImportError as e:
    print(f"✗ mcp.server.stdio : {e}")

try:
    from mcp.server.models import InitializationOptions

    print("✓ InitializationOptions  mcp.server.models ")
except ImportError:
    try:
        from mcp import InitializationOptions

        print("✓ InitializationOptions  mcp ")
    except ImportError as e:
        print(f"✗ InitializationOptions : {e}")

#  MCP 
import mcp

print(f"\nMCP : {getattr(mcp, '__version__', '')}")
print(f"MCP : {mcp.__file__}")
print(f"MCP : {dir(mcp)}")
