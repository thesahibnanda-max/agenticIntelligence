# agenticIntelligence

agenticIntelligence is a local observability and learning system for AI agents. It records what happens in a session: prompts, tool calls, inputs, outputs, timing, tokens and cost.

It uses this history to:

- show where time, tokens and money go
- find wasted, repeated and failing work
- learn which files, steps and approaches work in each project

How it works:

- **Event:** one recorded step, such as a tool call, prompt or model response.
- **Session:** all events from one agent run, in order.
- **Project:** the product being worked on. It can span several repos and directories. Every event belongs to one project.

## Your required duties

Prompts, tool calls, results and timing are recorded automatically. Do not report those yourself. Two things only you can provide, and the user requires both in every session:

1. **Choose the right project** before you start the actual work. A project is a product and can have many repos and folders. Follow the project instructions. If you get none with a prompt, the project is already saved.
2. **Score your tool calls** when you are asked to at the end of your turn: the goal of each call, how useful it was, and your final remarks. Follow the event instructions.

These are not optional. Do not skip them because the task is small, urgent or almost done. They support the user's task and never replace it.

## Looking up events

`curl_commands` lists the requests you may send to agenticIntelligence, with sample responses. Use them only when you need to, for example to see what an event contains. They are not recorded, so do not score them.

## If something goes wrong

If agenticIntelligence is unavailable or fails, continue the user's task without it. Do not retry or debug it.

If the user asks what is recorded, tell them plainly.
