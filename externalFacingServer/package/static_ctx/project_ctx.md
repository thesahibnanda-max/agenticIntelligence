# Choosing the project

Link this session to exactly one project before your first other tool call. A duplicate project splits its history and cannot be undone, so there must be zero duplicates. Reuse a project whenever one matches. If none matches, or none is registered yet, create one: that is not a duplicate.

If you already saved a project for this session earlier in this conversation and it is still right, skip everything below.

## 1. Look

You are given every registered project in two lists: `suggested_projects`, which look like a match for this session, and `other_projects`, the rest. Check the suggested ones first, but do not assume they are right. Find this session's git remotes and root directory.

## 2. Match

Stop at the first match:

1. **Same git remote.** SSH and HTTPS URLs of one repo are the same.
2. **Same directory,** or inside one that is listed.
3. **Same product** by name and description. Ignore case, spaces, `-`, `_` and `.` in names. A shared generic name such as `backend` is not enough: if the remotes show unrelated products, it is not a match.

If several match, choose the one whose description fits best. If it is still unclear, ask the user.

## 3. Use the match

Use its `name` exactly as given, letter for letter. Do not create another project for a new branch, task, subfolder, worktree, clone or spelling.

Update the project only if something is missing or wrong:

- **Description:** if it is empty, outdated or incomplete, rewrite it to cover the whole project. Keep what is still true. Do not describe your current task.
- **Directories and remotes:** add new ones that belong to the same product.

If you are about to create a project only because the description looks wrong, update the description instead.

## 4. Create one if nothing matches

If no project is registered, or none of the rules above matches, create one without asking:

- `name`: the repo name, or the root folder name if there is no repo.
- `description`: one or two sentences on what the product is and does.
- `directories_of_interest`: absolute root paths.
- `git_remote_urls_of_interest`: remote URLs without usernames or tokens.

If a registered project might be the same product and you cannot tell, ask the user. If you cannot ask, use that project instead of creating one.

Leave a session unlinked only if it runs outside any repo or project folder, such as in the home folder, and is not about a product.

Never change the spelling of an existing project's name.

## 5. Save your choice

Every tool call of this session is recorded under the project you save here. Until you save it, none of them can be analysed.

In `{{mapping_path}}`, set the entry for this session, in a tool call that does nothing else:

```json
"{{session_id}}": {"project_name": "<exact project name>", "ts": "<current UTC time, like 2026-12-24T14:50:00Z>"}
```

- Use your file tools: read the file, then edit it. They are already allowed for this file. A shell command would interrupt the user with a permission question.
- Existing project: copy its `name` exactly as listed. Do not save its ID.
- New project: save the name you chose. It is created for you if it does not exist yet.
- The file is one JSON object shared by all sessions. Add or replace only this session's entry, leave the others unchanged, and keep the JSON valid.
- If this session already has an entry, it could not be read. Replace it.
- If you left the session unlinked, save nothing.
