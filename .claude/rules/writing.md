# Writing rules

Write docs, code comments, commit messages and developer log messages in plain English. The goal is
text that a person who has English as a second language, and an AI model, read once and understand.

These rules apply to new text and to text that you change for a different reason. Do not rewrite
text only to follow these rules, because a rewrite can change the meaning.

## Rules

1. Use short sentences. A sentence has 25 words or fewer.
2. Use the active voice. "The middleware sets the header", not "The header is set by the
   middleware".
3. Write an instruction as a command. "Run `make check` first", not "`make check` should be run
   first".
4. Put one instruction in one sentence, with the condition first. "If the port is not valid, panic
   at boot."
5. Use one name for one thing. Use the name from the code or from the RFC.
6. Use common words. Do not use idioms, slang or jokes.
7. State facts in the present tense. Do not write what the code "would" or "should" do. Write what
   it does.
8. Give the reason for a rule that is not obvious. Start the reason with "because".
9. Use a list or a table for three or more items. Number the steps when the order matters.
10. Give the file path for a fact about the code, and the RFC section for a fact about HTTP.

## What does not follow these rules

- Identifiers, file names and command lines.
- Text that a tool, a compiler or a standard gives, for example a quote from an RFC.

## Before you write a statement about the code

Read the code that the statement is about. A comment or a doc that says more than the code does is a
defect.
