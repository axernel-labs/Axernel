from __future__ import annotations

from collections.abc import Mapping
from typing import Any, TypeVar

from attrs import define as _attrs_define

from ..types import UNSET, Unset

T = TypeVar("T", bound="GitHubSkillSource")


@_attrs_define
class GitHubSkillSource:
    """
    Attributes:
        ref (str): Branch or tag fetched when preparing a fresh session.
        url (str): Public GitHub repository URL.
        path (str | Unset): Optional directory within the repository.
    """

    ref: str
    url: str
    path: str | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        ref = self.ref

        url = self.url

        path = self.path

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "ref": ref,
                "url": url,
            }
        )
        if path is not UNSET:
            field_dict["path"] = path

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        d = dict(src_dict)
        ref = d.pop("ref")

        url = d.pop("url")

        path = d.pop("path", UNSET)

        git_hub_skill_source = cls(
            ref=ref,
            url=url,
            path=path,
        )

        return git_hub_skill_source
