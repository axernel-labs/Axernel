from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define
from attrs import field as _attrs_field

T = TypeVar("T", bound="ProjectUsageTotals")


@_attrs_define
class ProjectUsageTotals:
    """Usage summed over recorded runs. Runs still being measured are counted in pendingRuns and are not in the totals yet.

    Attributes:
        cache_read_input_tokens (int):
        cache_write_input_tokens (int):
        cost_usd (str): Sum of known costs for matching recorded runs, in US dollars.
        failed_requests (int):
        input_tokens (int): Input tokens, including cached ones.
        output_tokens (int): Output tokens, including reasoning ones.
        pending_runs (int):
        reasoning_output_tokens (int):
        recorded_runs (int):
        requests (int):
        sessions (int): Distinct sessions with matching runs.
        unavailable_runs (int): Runs whose usage cannot be measured, for example with direct model access.
        unpriced_runs (int): Recorded runs with unknown cost.
    """

    cache_read_input_tokens: int
    cache_write_input_tokens: int
    cost_usd: str
    failed_requests: int
    input_tokens: int
    output_tokens: int
    pending_runs: int
    reasoning_output_tokens: int
    recorded_runs: int
    requests: int
    sessions: int
    unavailable_runs: int
    unpriced_runs: int
    additional_properties: dict[str, Any] = _attrs_field(init=False, factory=dict)

    def to_dict(self) -> dict[str, Any]:
        cache_read_input_tokens = self.cache_read_input_tokens

        cache_write_input_tokens = self.cache_write_input_tokens

        cost_usd = self.cost_usd

        failed_requests = self.failed_requests

        input_tokens = self.input_tokens

        output_tokens = self.output_tokens

        pending_runs = self.pending_runs

        reasoning_output_tokens = self.reasoning_output_tokens

        recorded_runs = self.recorded_runs

        requests = self.requests

        sessions = self.sessions

        unavailable_runs = self.unavailable_runs

        unpriced_runs = self.unpriced_runs

        field_dict: dict[str, Any] = {}
        field_dict.update(self.additional_properties)
        field_dict.update(
            {
                "cacheReadInputTokens": cache_read_input_tokens,
                "cacheWriteInputTokens": cache_write_input_tokens,
                "costUsd": cost_usd,
                "failedRequests": failed_requests,
                "inputTokens": input_tokens,
                "outputTokens": output_tokens,
                "pendingRuns": pending_runs,
                "reasoningOutputTokens": reasoning_output_tokens,
                "recordedRuns": recorded_runs,
                "requests": requests,
                "sessions": sessions,
                "unavailableRuns": unavailable_runs,
                "unpricedRuns": unpriced_runs,
            }
        )

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        cache_read_input_tokens = d.pop("cacheReadInputTokens")

        cache_write_input_tokens = d.pop("cacheWriteInputTokens")

        cost_usd = d.pop("costUsd")

        failed_requests = d.pop("failedRequests")

        input_tokens = d.pop("inputTokens")

        output_tokens = d.pop("outputTokens")

        pending_runs = d.pop("pendingRuns")

        reasoning_output_tokens = d.pop("reasoningOutputTokens")

        recorded_runs = d.pop("recordedRuns")

        requests = d.pop("requests")

        sessions = d.pop("sessions")

        unavailable_runs = d.pop("unavailableRuns")

        unpriced_runs = d.pop("unpricedRuns")

        project_usage_totals = cls(
            cache_read_input_tokens=cache_read_input_tokens,
            cache_write_input_tokens=cache_write_input_tokens,
            cost_usd=cost_usd,
            failed_requests=failed_requests,
            input_tokens=input_tokens,
            output_tokens=output_tokens,
            pending_runs=pending_runs,
            reasoning_output_tokens=reasoning_output_tokens,
            recorded_runs=recorded_runs,
            requests=requests,
            sessions=sessions,
            unavailable_runs=unavailable_runs,
            unpriced_runs=unpriced_runs,
        )

        project_usage_totals.additional_properties = d
        return project_usage_totals

    @property
    def additional_keys(self) -> list[str]:
        return list(self.additional_properties.keys())

    def __getitem__(self, key: str) -> Any:
        return self.additional_properties[key]

    def __setitem__(self, key: str, value: Any) -> None:
        self.additional_properties[key] = value

    def __delitem__(self, key: str) -> None:
        del self.additional_properties[key]

    def __contains__(self, key: str) -> bool:
        return key in self.additional_properties
