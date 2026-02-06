#!/usr/bin/env python3
"""
OLD-MONKEY MCP Server Package

A Model Context Protocol server that provides access to the OLD-MONKEY knowledge management API.
"""

__version__ = "1.0.0"
__author__ = "OLD-MONKEY Team"
__description__ = "OLD-MONKEY MCP Server - Model Context Protocol server for OLD-MONKEY API"

from .old_monkey_mcp_server import OldMonkeyClient, run

__all__ = ["OldMonkeyClient", "run"]
