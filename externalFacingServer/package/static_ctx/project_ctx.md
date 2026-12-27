# Choosing the project

Link this session to the one project it belongs to before you start the actual work. Choose with care: a wrong project mixes unrelated work, a duplicate splits one history, and calls that already have a project can never be moved.

If you already saved a project in this session and it still fits, skip this. If the work has moved to another product, change the entry. That counts for new calls only.

## What a project is

**A project is a product, not a repo or a folder.** Everything that is built, released or used together is one project, however many repos and folders it has: the backend, website, app, workers, infrastructure and docs of one product.

- A branch, worktree, clone, subfolder, ticket or task is never a project of its own.
- Being in the same company, GitHub organisation or parent folder does not make two repos one product.

## 1. Find out what this session is about

It started in {{directory}}, with {{git_remote_url}}.

Go by what the user wants, which can be about another folder than this one. If it isn't clear, look first, for example at the git remotes, the README or AGENTS.md. Calls you make before saving are added to the project you save.

## 2. Compare it with every registered project

`suggested_projects` share the remote or folder. `other_projects` are the rest, and the right one can be there too. Read both lists completely, then take the first that is true:

1. **Same git remote,** or inside a listed folder: that project. If several match, for example because one repo holds several products, take the one whose description fits the work.
2. **Another part of a registered product:** that project. This needs evidence, such as docs or code that name the product, one part using the other, or the user saying so. A similar or common name such as `backend` is not evidence.
3. **Certainly none of them:** a new project.

Names that differ only in case, spaces, `-`, `_` or `.` are the same project.

**Check yourself before saving:** would the user look for this work under that name? If two answers are possible, ask the user and name the options. If you can't ask, save nothing for now: the calls are kept, and you are asked again with the next prompt. Also save nothing if the session is not about any product.

## 3. Save it

In `{{mapping_path}}`, set the entry for this session:

```json
"{{session_id}}": {
  "project_name": "<name>",
  "description": "<what the whole product is and which parts it has>",
  "directories_of_interest": ["<full path of each folder of the product>"],
  "git_remote_urls_of_interest": ["<remote of each repo of the product>"],
  "ts": "<current UTC time, like 2026-12-24T14:50:00Z>"
}
```

- `project_name`: copy the name of a registered project letter for letter, never its ID. Name a new project after the product, or after the repo if the product is one repo. Never use a common name such as `backend` alone.
- `description`: one to three sentences, at most 400 characters, about the whole product and never about your task. Leave it out if the registered one is still right. If it is empty or incomplete, write a better one and keep what is still true.
- Folders and remotes: every one you are sure of that is not listed yet, not only this session's. They are added and never removed. Leave out folders that also hold other products.

Later sessions find the project by these details, so fill in what is missing.

Read the file and edit it with your file tools, which are already allowed for it. A shell command would interrupt the user. The file is one JSON object shared by all sessions: change only this session's entry and keep the JSON valid. If this session already has an entry, it could not be read, so replace it.
