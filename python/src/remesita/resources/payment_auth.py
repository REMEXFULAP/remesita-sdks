from __future__ import annotations

from typing import Any, Dict, Optional, Sequence

from ._base import BaseResource, _compact


def _normalize_fee_assumed_by(data: Any) -> Any:
    if isinstance(data, dict):
        if "feeAssumedBy" in data or "feeAassumedBy" in data:
            normalized = (
                data.get("feeAssumedBy")
                if data.get("feeAssumedBy") is not None
                else data.get("feeAassumedBy")
            )
            if normalized is not None:
                data["feeAssumedBy"] = normalized
    return data


class PaymentAuthResource(BaseResource):
    """Business payment authorization flow endpoints."""

    def initiate(
        self,
        business_unit_id: str,
        concept: str,
        account: str,
        *,
        amount: Optional[float] = None,
        fee_assumed_by: Optional[str] = None,
        payment_authorization_token: Optional[str] = None,
        custom_id: Optional[str] = None,
        ipn_url: Optional[str] = None,
        intent: Optional[str] = None,
        distribution: Optional[Sequence[Dict[str, Any]]] = None,
        subscription: Optional[Dict[str, Any]] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """POST /rest/v1/payment/initiate — Initiate a direct payment capture or quotation."""
        body: Dict[str, Any] = _compact(
            {
                "businessUnitId": business_unit_id,
                "amount": amount,
                "concept": concept,
                "account": account,
                "feeAssumedBy": fee_assumed_by,
                "paymentAuthorizationToken": payment_authorization_token,
                "customId": custom_id,
                "ipnUrl": ipn_url,
                "intent": intent,
                "distribution": list(distribution) if distribution is not None else None,
                "subscription": subscription,
            }
        )
        body.update(_compact(extra))
        if "feeAssumedBy" not in body and "feeAassumedBy" in body:
            body["feeAssumedBy"] = body.pop("feeAassumedBy")
        result = self._http.request("POST", "/rest/v1/payment/initiate", json_body=body)
        return _normalize_fee_assumed_by(result)

    def init_authorization(
        self,
        business_unit_id: str,
        account: str,
        *,
        fee_assumed_by: Optional[str] = None,
        distribution: Optional[Sequence[Dict[str, Any]]] = None,
        subscription: Optional[Dict[str, Any]] = None,
        **extra: Any,
    ) -> Dict[str, Any]:
        """POST /rest/v1/payment/authorization/init — Start reusable payer authorization flow."""
        body: Dict[str, Any] = _compact(
            {
                "businessUnitId": business_unit_id,
                "account": account,
                "feeAssumedBy": fee_assumed_by,
                "distribution": list(distribution) if distribution is not None else None,
                "subscription": subscription,
            }
        )
        body.update(_compact(extra))
        return self._http.request("POST", "/rest/v1/payment/authorization/init", json_body=body)

    def request_authorization_code(
        self,
        payment_session: str,
        channel: str,
    ) -> Dict[str, Any]:
        """POST /rest/v1/payment/authorization/request — Dispatch 2FA code to payer channel."""
        body = {
            "paymentSession": payment_session,
            "channel": channel,
        }
        return self._http.request("POST", "/rest/v1/payment/authorization/request", json_body=body)

    def validate_authorization(
        self,
        payment_session: str,
        payment_authorization_token: str,
        code: str,
        *,
        recipient_account: Optional[str] = None,
    ) -> Dict[str, Any]:
        """POST /rest/v1/payment/authorization/validate — Validate 2FA code and issue token."""
        body = _compact(
            {
                "paymentSession": payment_session,
                "paymentAuthorizationToken": payment_authorization_token,
                "code": code,
                "recipientAccount": recipient_account,
            }
        )
        return self._http.request("POST", "/rest/v1/payment/authorization/validate", json_body=body)
