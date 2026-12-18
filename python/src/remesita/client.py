from __future__ import annotations

from typing import Any, Dict, Mapping, Optional

from .errors import ValidationError
from .http import (
    DEFAULT_BASE_URL,
    DEFAULT_MAX_RETRIES,
    DEFAULT_TIMEOUT,
    HttpClient,
    Sleeper,
    Transport,
)
from .resources import (
    AccountResource,
    AuthResource,
    OrdersResource,
    PaymentAuthResource,
    PaymentLinksResource,
    WalletResource,
)


def calculate_merchant_amount(
    net_amount: float,
    fee_percentage: float = 0.0,
    fixed_fee: float = 0.0,
) -> float:
    """Calculate the gross charge amount needed for the merchant to net ``net_amount``.

    Uses ``gross = (net_amount + fixed_fee) / (1 - fee_percentage / 100)``,
    rounded to two decimal places.
    """
    if net_amount < 0:
        raise ValidationError("net_amount must be non-negative.")
    if fee_percentage < 0 or fee_percentage >= 100:
        raise ValidationError("fee_percentage must be >= 0 and < 100.")
    if fixed_fee < 0:
        raise ValidationError("fixed_fee must be non-negative.")

    divisor = 1.0 - (float(fee_percentage) / 100.0)
    gross = (float(net_amount) + float(fixed_fee)) / divisor
    return round(gross, 2)


class RemesitaClient:
    """Official client for the Remesita REST API."""

    def __init__(
        self,
        *,
        api_key: Optional[str] = None,
        api_secret: Optional[str] = None,
        access_token: Optional[str] = None,
        base_url: str = DEFAULT_BASE_URL,
        timeout: float = DEFAULT_TIMEOUT,
        max_retries: int = DEFAULT_MAX_RETRIES,
        transport: Optional[Transport] = None,
        sleeper: Optional[Sleeper] = None,
    ) -> None:
        self._http = HttpClient(
            api_key=api_key,
            api_secret=api_secret,
            access_token=access_token,
            base_url=base_url,
            timeout=timeout,
            max_retries=max_retries,
            transport=transport,
            sleeper=sleeper,
        )
        self.auth = AuthResource(self._http)
        self.account = AccountResource(self._http)
        self.payment_links = PaymentLinksResource(self._http)
        self.payment_auth = PaymentAuthResource(self._http)
        self.orders = OrdersResource(self._http)
        self.wallet = WalletResource(self._http)

    @property
    def base_url(self) -> str:
        return self._http.base_url

    @property
    def access_token(self) -> Optional[str]:
        return self._http.access_token

    def set_access_token(self, token: Optional[str]) -> Optional[str]:
        """Set and normalize the client's bearer access token."""
        return self._http.set_access_token(token)

    @staticmethod
    def calculate_merchant_amount(
        net_amount: float,
        fee_percentage: float = 0.0,
        fixed_fee: float = 0.0,
    ) -> float:
        """Calculate the gross amount required to net ``net_amount`` after fees."""
        return calculate_merchant_amount(
            net_amount,
            fee_percentage=fee_percentage,
            fixed_fee=fixed_fee,
        )

    def request(
        self,
        method: str,
        path: str,
        *,
        params: Optional[Mapping[str, Any]] = None,
        json_body: Optional[Any] = None,
        headers: Optional[Mapping[str, str]] = None,
        requires_auth: bool = True,
    ) -> Any:
        """Execute a raw request against the configured Remesita API base URL."""
        return self._http.request(
            method,
            path,
            params=params,
            json_body=json_body,
            headers=headers,
            requires_auth=requires_auth,
        )
