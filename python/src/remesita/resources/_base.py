from __future__ import annotations

from typing import Any, Dict
import urllib.parse

from ..http import HttpClient


def _compact(data: Dict[str, Any]) -> Dict[str, Any]:
    return {k: v for k, v in data.items() if v is not None}


def _quote(value: Any) -> str:
    return urllib.parse.quote(str(value), safe="")


class BaseResource:
    """Base class for Remesita API resource groups."""

    def __init__(self, http: HttpClient) -> None:
        self._http = http
