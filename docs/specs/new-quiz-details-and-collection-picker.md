# Spec: New Quiz details and collection picker

Status: ready-for-agent

Related: [Quiz generation from Study Notes](quiz-generation-from-study-notes.md), [ADR 0001](../adr/0001-all-quiz-creation-goes-through-the-draft-wizard.md)

## Problem Statement

Import opens the wizard on the Questions step, so the Details step, the only place to choose a collection, is skipped. Imported quizzes end up with no collection unless the user goes back a step.

The collection picker in Details is a flat dropdown of full paths. It gets hard to scan once collections are nested, and its "New collection…" always creates a top-level collection, while Home creates one inside the folder being viewed. The sheet for moving quizzes on Home has no way to create a collection at all.

## Solution

New Quiz keeps the method choice (Build, Import, Generate) as its first screen, and every path then goes Details → [Study Notes] → Questions → Review. Import opens the wizard on Details, filled in from the file.

Details picks the collection with the same sheet Home uses to move quizzes: browse the tree with breadcrumbs, or search by full path. The sheet can create a collection inside the folder being viewed.

## User Stories

1. As a user importing a file, I want the wizard to open on Details filled in from the file, so that I can check its values and pick a collection before the questions.
2. As a user importing a file, I want every Details field editable, so that I can fix a weak title or the wrong type without editing the file.
3. As a user, I want to browse my collections as a tree when picking one for a new quiz, so that nested collections are easy to find.
4. As a user, I want to search collections by name or full path in the same picker, so that I can jump to one I know.
5. As a user, I want to create a collection inside the folder I'm viewing in the picker, and have it selected, so that a new quiz can land in a new subcollection.
6. As a user moving quizzes from Home, I want the same "New collection here" action, so that I can move them into a collection that doesn't exist yet.
7. As a user, I want Details to show the chosen collection's full path, so that I know where the quiz will land.

## Implementation Decisions

- Import opens `CreateQuizScreen` on `WizardStep.details`. Details is filled from the file (title, description, type, max options) and nothing is locked.
- The dropdown `CollectionPicker` is replaced by a read-only field, "Collection (optional)", showing the full path or "No collection". Tapping it opens the collection sheet.
- `MoveToCollectionSheet` becomes `CollectionSheet`, used by Details and by Home's single and bulk move. It returns the chosen collection with its full path, or "no collection"; dismissing returns nothing.
- The sheet always opens at the top level. Its clear option reads "No collection" in Details (always shown) and "Remove from Collection" on Home (shown when there is a collection to remove).
- "New collection here" shows while browsing, not in search results. It creates the collection with `parent_id` set to the folder being viewed (top level at the root), selects it and closes the sheet.
- Editing a quiz still hides the collection picker. Moving a quiz stays a Home action.
- No API changes: `POST /collections` already takes `parent_id` and `POST /quizzes` takes `collection_id`.

## Out of Scope

- Changing a quiz's collection from the wizard in edit mode.
- Opening the sheet at the selected collection's folder.
- Moving collections.
