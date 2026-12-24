from __future__ import annotations

import datetime
from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="RunUsage")


@_attrs_define
class RunUsage:
    """Model usage measured by the model gateway. Absent until the run is assigned to a sandbox. Returned when getting or
    listing runs.

        Attributes:
            cache_read_input_tokens (int):
            cache_write_input_tokens (int):
            failed_requests (int):
            input_tokens (int): Input tokens, including cached ones.
            output_tokens (int): Output tokens, including reasoning ones.
            reasoning_output_tokens (int):
            requests (int):
            state (str): Known values are listed in RunUsageState; more may be added. pending: the run is active or ended
                moments ago. recorded: the totals are final. unavailable: usage cannot be measured; see unavailableReason.
            cost_usd (str | Unset): Decimal cost in US dollars at the model's prices. Absent until recorded, or when the
                gateway could not price a request.
            recorded_at (datetime.datetime | Unset):
            unavailable_reason (str | Unset): Set when state is unavailable. Known values are listed in
                RunUsageUnavailableReason; more may be added.
    """

    cache_read_input_tokens: int
    cache_write_input_tokens: int
    failed_requests: int
    input_tokens: int
    output_tokens: int
    reasoning_output_tokens: int
    requests: int
    state: str
    cost_usd: str | Unset = UNSET
    recorded_at: datetime.datetime | Unset = UNSET
    unavailable_reason: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        cache_read_input_tokens = self.cache_read_input_tokens

        cache_write_input_tokens = self.cache_write_input_tokens

        failed_requests = self.failed_requests

        input_tokens = self.input_tokens

        output_tokens = self.output_tokens

        reasoning_output_tokens = self.reasoning_output_tokens

        requests = self.requests

        state = self.state

        cost_usd = self.cost_usd

        recorded_at: str | Unset = UNSET
        if not isinstance(self.recorded_at, Unset):
            recorded_at = self.recorded_at.isoformat()

        unavailable_reason = self.unavailable_reason

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "cacheReadInputTokens": cache_read_input_tokens,
                "cacheWriteInputTokens": cache_write_input_tokens,
                "failedRequests": failed_requests,
                "inputTokens": input_tokens,
                "outputTokens": output_tokens,
                "reasoningOutputTokens": reasoning_output_tokens,
                "requests": requests,
                "state": state,
            }
        )
        if cost_usd is not UNSET:
            field_dict["costUsd"] = cost_usd
        if recorded_at is not UNSET:
            field_dict["recordedAt"] = recorded_at
        if unavailable_reason is not UNSET:
            field_dict["unavailableReason"] = unavailable_reason

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        cache_read_input_tokens = d.pop("cacheReadInputTokens")

        cache_write_input_tokens = d.pop("cacheWriteInputTokens")

        failed_requests = d.pop("failedRequests")

        input_tokens = d.pop("inputTokens")

        output_tokens = d.pop("outputTokens")

        reasoning_output_tokens = d.pop("reasoningOutputTokens")

        requests = d.pop("requests")

        state = d.pop("state")

        cost_usd = d.pop("costUsd", UNSET)

        _recorded_at = d.pop("recordedAt", UNSET)
        recorded_at: datetime.datetime | Unset
        if isinstance(_recorded_at, Unset):
            recorded_at = UNSET
        else:
            recorded_at = datetime.datetime.fromisoformat(_recorded_at)

        unavailable_reason = d.pop("unavailableReason", UNSET)

        run_usage = cls(
            cache_read_input_tokens=cache_read_input_tokens,
            cache_write_input_tokens=cache_write_input_tokens,
            failed_requests=failed_requests,
            input_tokens=input_tokens,
            output_tokens=output_tokens,
            reasoning_output_tokens=reasoning_output_tokens,
            requests=requests,
            state=state,
            cost_usd=cost_usd,
            recorded_at=recorded_at,
            unavailable_reason=unavailable_reason,
        )

        return run_usage
