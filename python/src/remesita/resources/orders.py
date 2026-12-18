from __future__ import annotations

from typing import Any, Dict, Optional

from ._base import BaseResource, _compact, _quote


class OrdersResource(BaseResource):
    """Operations, disbursements, budgets, P2P, and delivery zone endpoints."""

    def create(
        self,
        business_unit_id: str,
        sku: str,
        recipient_amount: float,
        recipient_account: str,
        recipient_name: str,
        recipient_phone: str,
        *,
        recipient_id_number: Optional[str] = None,
        recipient_email: Optional[str] = None,
        recipient_iso: Optional[str] = None,
        recipient_relationship: Optional[str] = None,
        reference: Optional[str] = None,
        payment_method: Optional[str] = None,
        sender_name: Optional[str] = None,
        sender_phone: Optional[str] = None,
        sender_email: Optional[str] = None,
        speed: Optional[str] = None,
        package_id: Optional[str] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """PUT /rest/v1/operation/order — Create and enqueue a disbursement or service order."""
        body: Dict[str, Any] = _compact(
            {
                "businessUnitId": business_unit_id,
                "sku": sku,
                "recipientAmount": recipient_amount,
                "recipientAccount": recipient_account,
                "recipientName": recipient_name,
                "recipientPhone": recipient_phone,
                "recipientIdNumber": recipient_id_number,
                "recipientEmail": recipient_email,
                "recipientIso": recipient_iso,
                "recipientRelationship": recipient_relationship,
                "reference": reference,
                "paymentMethod": payment_method,
                "senderName": sender_name,
                "senderPhone": sender_phone,
                "senderEmail": sender_email,
                "speed": speed,
                "packageId": package_id,
            }
        )
        body.update(_compact(extra))
        return self._http.request("PUT", "/rest/v1/operation/order", json_body=body)

    def get(self, reference: str) -> Dict[str, Any]:
        """GET /rest/v1/operation/order/{reference} — Get order status and details."""
        return self._http.request("GET", f"/rest/v1/operation/order/{_quote(reference)}")

    def calculate_budget(
        self,
        sku: str,
        recipient_amount: float,
        *,
        business_unit_id: Optional[str] = None,
        payment_method: Optional[str] = None,
        recipient_iso: Optional[str] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """POST /rest/v1/operation/budget — Calculate a live quotation/budget for a SKU."""
        body: Dict[str, Any] = _compact(
            {
                "businessUnitId": business_unit_id,
                "sku": sku,
                "recipientAmount": recipient_amount,
                "paymentMethod": payment_method,
                "recipientIso": recipient_iso,
            }
        )
        body.update(_compact(extra))
        return self._http.request("POST", "/rest/v1/operation/budget", json_body=body)

    def list_p2p(
        self,
        *,
        pg: Optional[int] = None,
        pg_size: Optional[int] = None,
        start: Optional[str] = None,
        end: Optional[str] = None,
    ) -> Any:
        """GET /rest/v1/operation/p2p — List paginated P2P operations."""
        params = _compact({"pg": pg, "pgSize": pg_size, "start": start, "end": end})
        return self._http.request("GET", "/rest/v1/operation/p2p", params=params or None)

    def list_delivery_zones(
        self,
        iso2: str,
        *,
        currency: Optional[str] = None,
        sku: Optional[str] = None,
    ) -> Any:
        """GET /rest/v1/operation/delivery-zone/{iso2} — List cash delivery zones for a country."""
        params = _compact({"currency": currency, "sku": sku})
        return self._http.request(
            "GET",
            f"/rest/v1/operation/delivery-zone/{_quote(iso2)}",
            params=params or None,
            requires_auth=False,
        )
