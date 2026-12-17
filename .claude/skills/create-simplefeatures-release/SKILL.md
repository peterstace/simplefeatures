---
name: create-simplefeatures-release
description: Prepare a new release of the simplefeatures Go module by performing a list of steps.
---

This skill contains instructions to prepare a new release of the
simplefeatures Go module.

1. Verify that the current working directory is the root of the simplefeatures
   repository.

2. Determine what the new version should be. Semantic versioning is used.
   Confirm with the user that the chosen version is correct. You may wish to
   look at the existing tags in the repository to determine the next version
   number.

3. Modify the `CHANGELOG.md`. The "Unreleased" section needs to be updated from
   `## Unreleased` to `## vX.Y.Z`.

4. Add the date to the new section in the `CHANGELOG.md`. The date should be in the format
   `YYYY-MM-DD`.

5. Check if we need to give thanks to any contributors. This could include
   people who have either had their PRs merged, or have reviewed PRs.

6. Commit the change to the `CHANGELOG.md` file and push it.

7. Create a new tag for the release. The tag should be in the format `vX.Y.Z`.

8. Push the new tag to the remote repository.

9. Update the `CHANGELOG.md` file to add a new "Unreleased" section at the top. This should be added
   above the section for the new release.

10. Commit the change to the `CHANGELOG.md` file and push it.

11. Create a GitHub release using `gh release create`. Use the changelog entries
    for the new version as the release notes. Important details:
    - Set `--latest` to mark it as the latest release.
    - Set `--discussion-category "Announcements"` to create an associated
      discussion.
    - Ensure each bullet point is on a single line (no line wrapping) to avoid
      GitHub's markdown rendering inserting unwanted line breaks.
