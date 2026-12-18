from __future__ import annotations

from typing import Any, Dict, Optional

from ._base import BaseResource


class AuthResource(BaseResource):
    """Authentication endpoints."""

    def authenticate(
        self,
        api_key: Optional[str] = None,
        api_secret: Optional[str] = None,
    ) -> Dict[str, Any]:
        """POST /rest/v1/auth — Exchange api_key and api_secret for an accessToken."""
        return self._http.authenticate(api_key=api_key, api_secret=api_secret)
