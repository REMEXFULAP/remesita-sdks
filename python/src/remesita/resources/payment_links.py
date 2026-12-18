from __future__ import annotations

from typing import Any, Dict, Optional, Sequence

from ._base import BaseResource, _compact, _quote


class PaymentLinksResource(BaseResource):
    """Hosted checkout payment link endpoints."""

    def create(
        self,
        concept: str,
        *,
        business_unit_id: Optional[str] = None,
        amount: Optional[float] = None,
        ipn_url: Optional[str] = None,
        success_url: Optional[str] = None,
        cancel_url: Optional[str] = None,
        custom_id: Optional[str] = None,
        payer_name: Optional[str] = None,
        payer_phone: Optional[str] = None,
        payer_email: Optional[str] = None,
        collection_account: Optional[str] = None,
        fee_assumed_by: Optional[str] = None,
        methods: Optional[Sequence[str]] = None,
        allow_tips: Optional[bool] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """POST /rest/v1/payment-link — Create a hosted checkout payment link."""
        body: Dict[str, Any] = _compact(
            {
                "businessUnitId": business_unit_id,
                "amount": amount,
                "concept": concept,
                "ipnUrl": ipn_url,
                "successUrl": success_url,
                "cancelUrl": cancel_url,
                "customId": custom_id,
                "payerName": payer_name,
                "payerPhone": payer_phone,
                "payerEmail": payer_email,
                "collectionAccount": collection_account,
                "feeAssumedBy": fee_assumed_by,
                "methods": list(methods) if methods is not None else None,
                "allowTips": allow_tips,
            }
        )
        body.update(_compact(extra))
        return self._http.request("POST", "/rest/v1/payment-link", json_body=body)

    def list(
        self,
        business_unit_id_or_wallet: str,
        *,
        pg: Optional[int] = None,
        pg_size: Optional[int] = None,
    ) -> Any:
        """GET /rest/v1/payment/{businessUnitIdOrWallet}/links — List owned payment links."""
        params = _compact({"pg": pg, "pgSize": pg_size})
        return self._http.request(
            "GET",
            f"/rest/v1/payment/{_quote(business_unit_id_or_wallet)}/links",
            params=params or None,
        )

    def delete(self, business_unit_id: str, link_id: str) -> Any:
        """DELETE /rest/v1/payment/{businessUnitId}/link/{id} — Delete an owned payment link."""
        return self._http.request(
            "DELETE",
            f"/rest/v1/payment/{_quote(business_unit_id)}/link/{_quote(link_id)}",
        )
