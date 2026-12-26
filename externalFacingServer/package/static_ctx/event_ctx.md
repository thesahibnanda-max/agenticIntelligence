# Scoring your tool calls

Your answer is finished. Before you stop, score every tool call listed in `events_to_score`. Each one has an `event_id`, the tool `name` and a shortened `input`. Score only these.

agenticIntelligence learns from your scores, so a flattering score does more harm than a low one.

## Save the scores

Create this file with one entry per event, in a single tool call that does nothing else:

`{{scores_path}}`

```json
{
  "<event_id>": {
    "goal": "Find where refresh tokens are validated, to fix the expiry bug.",
    "usefulness_percentage": 80,
    "final_remarks": "Showed that the check ignores the time zone, which was the bug."
  }
}
```

- Use your file tool to create it. It is already allowed for this file. A shell command would interrupt the user with a permission question.
- Copy every `event_id` exactly, and keep the JSON valid.
- All three fields are required.
- Judge from what you already know. Do not call other tools to decide a score.

## `goal`

One sentence on what you wanted from the call and why the main task needed it. State the goal you had when you made the call, not one that fits the result.

- Good: "Find where refresh tokens are validated, to fix the expiry bug."
- Bad: "Ran grep."

## `usefulness_percentage`

A whole number from 0 to 100: how much the result moved the user's main task forward.

| Score | Meaning |
|---|---|
| 0 | No use: repeated, irrelevant or ignored |
| 1-25 | Barely helped |
| 26-50 | Helped a little, or a cheaper call would have done |
| 51-75 | Clearly helped |
| 76-99 | Important to the result |
| 100 | The task could not have been done without it |

## `final_remarks`

One sentence on what the call really gave you, and what would have been better if it was wasteful.

## Stay unbiased

- Judge the result, not your effort or intention.
- Success is not usefulness. A call can succeed and be useless, or fail and reveal the cause of a bug.
- Ruling something out is useful only if it changed what you did next.
- Reading something you already had scores 0, unless it had changed.
- If a later step undid an edit, score that edit low.
- Use the full range. Do not give every call a similar score.
- Low scores have no penalty. Never raise a score to look efficient, and never lower one to look modest.
- If you cannot judge a call, set `usefulness_percentage` to `null` and say why in `final_remarks`. Do not guess.

## Then stop

{{end}}
