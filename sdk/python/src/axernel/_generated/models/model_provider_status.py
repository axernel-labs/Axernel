from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.model_provider_condition import ModelProviderCondition


T = TypeVar("T", bound="ModelProviderStatus")


@_attrs_define
class ModelProviderStatus:
    """
    Attributes:
        conditions (list[ModelProviderCondition] | Unset):
    """

    conditions: list[ModelProviderCondition] | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        conditions: list[dict[str, Any]] | Unset = UNSET
        if not isinstance(self.conditions, Unset):
            conditions = []
            for conditions_item_data in self.conditions:
                conditions_item = conditions_item_data.to_dict()
                conditions.append(conditions_item)

        field_dict: dict[str, Any] = {}

        field_dict.update({})
        if conditions is not UNSET:
            field_dict["conditions"] = conditions

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.model_provider_condition import ModelProviderCondition  # noqa: PLC0415

        d = dict(src_dict)
        _conditions = d.pop("conditions", UNSET)
        conditions: list[ModelProviderCondition] | Unset = UNSET
        if _conditions is not UNSET:
            conditions = []
            for conditions_item_data in _conditions:
                conditions_item = ModelProviderCondition.from_dict(conditions_item_data)

                conditions.append(conditions_item)

        model_provider_status = cls(
            conditions=conditions,
        )

        return model_provider_status
