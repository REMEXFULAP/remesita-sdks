from __future__ import annotations

from typing import Any, Dict, Optional

from ._base import BaseResource, _compact, _quote


class AccountResource(BaseResource):
    """Profile, business units, balance, and limits endpoints."""

    def get_profile(self) -> Dict[str, Any]:
        """GET /rest/v1/me — Get authenticated customer profile."""
        return self._http.request("GET", "/rest/v1/me")

    def update_profile(
        self,
        *,
        name: Optional[str] = None,
        gender: Optional[str] = None,
        country_iso: Optional[str] = None,
        phone: Optional[str] = None,
        payload: Optional[Dict[str, Any]] = None,
    ) -> Dict[str, Any]:
        """PATCH /rest/v1/me — Update authenticated customer profile fields."""
        body: Dict[str, Any] = dict(payload) if payload else {}
        body.update(
            _compact(
                {
                    "name": name,
                    "gender": gender,
                    "countryIso": country_iso,
                    "phone": phone,
                }
            )
        )
        return self._http.request("PATCH", "/rest/v1/me", json_body=body)

    def list_businesses(self) -> Any:
        """GET /rest/v1/business — List business units owned by the authenticated user."""
        return self._http.request("GET", "/rest/v1/business")

    def lookup_user_by_code(self, code: str) -> Dict[str, Any]:
        """GET /rest/v1/user/lookup-code/{code} — Look up customer details by code."""
        return self._http.request("GET", f"/rest/v1/user/lookup-code/{_quote(code)}")

    def get_balance(self) -> Dict[str, Any]:
        """GET /rest/v1/balance — Get consolidated wallet/account balance."""
        return self._http.request("GET", "/rest/v1/balance")

    def get_limits(self, locale: Optional[str] = None) -> Dict[str, Any]:
        """GET /rest/v1/limits — Get level limits and enabled SKUs."""
        params = _compact({"locale": locale})
        return self._http.request("GET", "/rest/v1/limits", params=params or None)
