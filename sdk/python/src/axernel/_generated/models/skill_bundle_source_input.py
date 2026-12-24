from __future__ import annotations

from collections.abc import Mapping
from typing import TYPE_CHECKING, Any, TypeVar

from attrs import define as _attrs_define

from ..models.skill_bundle_source_type import SkillBundleSourceType
from ..types import UNSET, Unset

if TYPE_CHECKING:
    from ..models.archive_skill_source import ArchiveSkillSource
    from ..models.git_hub_skill_source import GitHubSkillSource
    from ..models.inline_skill_source_input import InlineSkillSourceInput


T = TypeVar("T", bound="SkillBundleSourceInput")


@_attrs_define
class SkillBundleSourceInput:
    """Provide exactly one source configuration matching type.

    Attributes:
        type_ (SkillBundleSourceType):
        archive (ArchiveSkillSource | Unset):
        github (GitHubSkillSource | Unset):
        inline (InlineSkillSourceInput | Unset):
    """

    type_: SkillBundleSourceType
    archive: ArchiveSkillSource | Unset = UNSET
    github: GitHubSkillSource | Unset = UNSET
    inline: InlineSkillSourceInput | Unset = UNSET

    def to_dict(self) -> dict[str, Any]:
        type_ = self.type_.value

        archive: dict[str, Any] | Unset = UNSET
        if not isinstance(self.archive, Unset):
            archive = self.archive.to_dict()

        github: dict[str, Any] | Unset = UNSET
        if not isinstance(self.github, Unset):
            github = self.github.to_dict()

        inline: dict[str, Any] | Unset = UNSET
        if not isinstance(self.inline, Unset):
            inline = self.inline.to_dict()

        field_dict: dict[str, Any] = {}

        field_dict.update(
            {
                "type": type_,
            }
        )
        if archive is not UNSET:
            field_dict["archive"] = archive
        if github is not UNSET:
            field_dict["github"] = github
        if inline is not UNSET:
            field_dict["inline"] = inline

        return field_dict

    @classmethod
    def from_dict(cls: type[T], src_dict: Mapping[str, Any]) -> T:
        from ..models.archive_skill_source import ArchiveSkillSource  # noqa: PLC0415
        from ..models.git_hub_skill_source import GitHubSkillSource  # noqa: PLC0415
        from ..models.inline_skill_source_input import InlineSkillSourceInput  # noqa: PLC0415

        d = dict(src_dict)
        type_ = SkillBundleSourceType(d.pop("type"))

        _archive = d.pop("archive", UNSET)
        archive: ArchiveSkillSource | Unset
        if isinstance(_archive, Unset):
            archive = UNSET
        else:
            archive = ArchiveSkillSource.from_dict(_archive)

        _github = d.pop("github", UNSET)
        github: GitHubSkillSource | Unset
        if isinstance(_github, Unset):
            github = UNSET
        else:
            github = GitHubSkillSource.from_dict(_github)

        _inline = d.pop("inline", UNSET)
        inline: InlineSkillSourceInput | Unset
        if isinstance(_inline, Unset):
            inline = UNSET
        else:
            inline = InlineSkillSourceInput.from_dict(_inline)

        skill_bundle_source_input = cls(
            type_=type_,
            archive=archive,
            github=github,
            inline=inline,
        )

        return skill_bundle_source_input
