"""Selected skills are loaded without allowing duplicate names or links."""

from pathlib import Path

import pytest

from axernel_strands_runner.skills import load_selected_skills


def skill(directory: Path, *, name: str, instruction: str = "Read the checklist.") -> Path:
    directory.mkdir(parents=True)
    (directory / "SKILL.md").write_text(
        f"---\nname: {name}\ndescription: Reviews code.\n---\n{instruction}",
        encoding="utf-8",
    )
    return directory


def test_selected_skill_loads_with_its_resources(tmp_path: Path) -> None:
    first = skill(tmp_path / "first" / "review", name="review")
    references = first / "references"
    references.mkdir()
    (references / "checklist.md").write_text("Check correctness.", encoding="utf-8")

    selected = load_selected_skills([str(first)])
    assert [item.name for item in selected] == ["review"]


def test_selected_skills_reject_links_and_duplicate_names(tmp_path: Path) -> None:
    first = skill(tmp_path / "first" / "review", name="review")
    second = skill(tmp_path / "second" / "review", name="review")
    with pytest.raises(ValueError, match="unique"):
        load_selected_skills([str(first), str(second)])

    (first / "references").symlink_to(second)
    with pytest.raises(ValueError, match="symbolic link"):
        load_selected_skills([str(first)])


def test_selected_skill_uses_strict_name_validation(tmp_path: Path) -> None:
    directory = skill(tmp_path / "wrong-directory", name="review")
    with pytest.raises(ValueError, match="directory"):
        load_selected_skills([str(directory)])
