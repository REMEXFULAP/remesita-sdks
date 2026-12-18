from __future__ import annotations

from typing import Any, Dict, Optional

from ._base import BaseResource, _compact, _quote


class WalletResource(BaseResource):
    """Wallet summary, transactions, export, P2P transfers, and cancellation endpoints."""

    def get(self) -> Dict[str, Any]:
        """GET /rest/v1/wallet — Get wallet address, balances, quota, and recent transactions."""
        return self._http.request("GET", "/rest/v1/wallet")

    def list_transactions(
        self,
        pg: int = 1,
        pg_size: int = 25,
        *,
        wallet_id: Optional[int] = None,
        balance_type: Optional[str] = None,
        currency: Optional[str] = None,
        q: Optional[str] = None,
        from_date: Optional[str] = None,
        to_date: Optional[str] = None,
    ) -> Any:
        """GET /rest/v1/wallet/transactions/{pg}/{pgSize} — List paginated wallet transactions."""
        params = _compact(
            {
                "walletId": wallet_id,
                "balanceType": balance_type,
                "currency": currency,
                "q": q,
                "from": from_date,
                "to": to_date,
            }
        )
        return self._http.request(
            "GET",
            f"/rest/v1/wallet/transactions/{int(pg)}/{int(pg_size)}",
            params=params or None,
        )

    def export_transactions(
        self,
        *,
        format: Optional[str] = None,
        email: Optional[str] = None,
        balance_type: Optional[str] = None,
        currency: Optional[str] = None,
        q: Optional[str] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """POST /rest/v1/wallet/transactions/export — Trigger wallet transactions export."""
        body: Dict[str, Any] = _compact(
            {
                "format": format,
                "email": email,
                "balanceType": balance_type,
                "currency": currency,
                "q": q,
            }
        )
        body.update(_compact(extra))
        return self._http.request(
            "POST",
            "/rest/v1/wallet/transactions/export",
            json_body=body if body else None,
        )

    def transfer(
        self,
        uid: str,
        amount: float,
        *,
        memo: Optional[str] = None,
        bid: Optional[str] = None,
        speed: Optional[str] = None,
        ref: Optional[str] = None,
        sess: Optional[str] = None,
        totp_code: Optional[str] = None,
        totp_seed: Optional[str] = None,
        transfer_authorization_code: Optional[str] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """POST /rest/v1/wallet/transfer/{uid} — Execute a P2P/C2C wallet transfer."""
        body: Dict[str, Any] = _compact(
            {
                "amount": amount,
                "memo": memo,
                "bid": bid,
                "speed": speed,
                "ref": ref,
                "sess": sess,
                "totpCode": totp_code,
            }
        )
        body.update(_compact(extra))

        headers = _compact(
            {
                "x-totp-code": totp_code,
                "x-totp-seed": totp_seed,
                "x-transfer-autorization-code": transfer_authorization_code,
            }
        )

        return self._http.request(
            "POST",
            f"/rest/v1/wallet/transfer/{_quote(uid)}",
            json_body=body,
            headers=headers or None,
        )

    def cancel_transfer(self, tid: str) -> Dict[str, Any]:
        """DELETE /rest/v1/wallet/transfer/{tid}/cancel — Cancel an owned scheduled transfer."""
        return self._http.request("DELETE", f"/rest/v1/wallet/transfer/{_quote(tid)}/cancel")
