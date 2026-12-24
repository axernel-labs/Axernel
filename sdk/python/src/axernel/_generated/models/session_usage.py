from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="SessionUsage")


@_attrs_define
class SessionUsage:
    """Model usage of the session's runs, summed over recorded runs. Runs still being measured are counted in pendingRuns
    and are not in the totals yet.

        Attributes:
            cache_read_input_tokens (int):
            cache_write_input_tokens (int):
            failed_requests (int):
            input_tokens (int): Input tokens, including cached ones.
            output_tokens (int): Output tokens, including reasoning ones.
            pending_runs (int):
            reasoning_output_tokens (int):
            recorded_runs (int):
            requests (int):
            unavailable_runs (int): Runs whose usage cannot be measured, for example with direct model access.
            cost_usd (str | Unset): Decimal cost in US dollars of the recorded runs. Absent when a recorded run could not be
                priced.
    """

    cache_read_input_tokens: int
    cache_write_input_tokens: int
    failed_requests: int
    input_tokens: int
    output_tokens: int
    pending_runs: int
    reasoning_output_tokens: int
    recorded_runs: int
    requests: int
    unavailable_runs: int
    cost_usd: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        cache_read_input_tokens = self.cache_read_input_tokens

        cache_write_input_tokens = self.cache_write_input_tokens

        failed_requests = self.failed_requests

        input_tokens = self.input_tokens

        output_tokens = self.output_tokens

        pending_runs = self.pending_runs

        reasoning_output_tokens = self.reasoning_output_tokens

        recorded_runs = self.recorded_runs

        requests = self.requests

        unavailable_runs = self.unavailable_runs

        cost_usd = self.cost_usd

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "cacheReadInputTokens": cache_read_input_tokens,
                "cacheWriteInputTokens": cache_write_input_tokens,
                "failedRequests": failed_requests,
                "inputTokens": input_tokens,
                "outputTokens": output_tokens,
                "pendingRuns": pending_runs,
                "reasoningOutputTokens": reasoning_output_tokens,
                "recordedRuns": recorded_runs,
                "requests": requests,
                "unavailableRuns": unavailable_runs,
            }
        )
        if cost_usd is not UNSET:
            field_dict["costUsd"] = cost_usd

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        cache_read_input_tokens = d.pop("cacheReadInputTokens")

        cache_write_input_tokens = d.pop("cacheWriteInputTokens")

        failed_requests = d.pop("failedRequests")

        input_tokens = d.pop("inputTokens")

        output_tokens = d.pop("outputTokens")

        pending_runs = d.pop("pendingRuns")

        reasoning_output_tokens = d.pop("reasoningOutputTokens")

        recorded_runs = d.pop("recordedRuns")

        requests = d.pop("requests")

        unavailable_runs = d.pop("unavailableRuns")

        cost_usd = d.pop("costUsd", UNSET)

        session_usage = cls(
            cache_read_input_tokens=cache_read_input_tokens,
            cache_write_input_tokens=cache_write_input_tokens,
            failed_requests=failed_requests,
            input_tokens=input_tokens,
            output_tokens=output_tokens,
            pending_runs=pending_runs,
            reasoning_output_tokens=reasoning_output_tokens,
            recorded_runs=recorded_runs,
            requests=requests,
            unavailable_runs=unavailable_runs,
            cost_usd=cost_usd,
        )

        return session_usage
