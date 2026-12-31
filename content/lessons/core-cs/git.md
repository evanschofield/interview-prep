---
id: lesson-102
slug: git
title: Git
section: core-cs
order: 13
summary: Understand commits and branches as objects and pointers, then merge, rebase, undo and search history safely.
minutes: 9
has_code: false
related_lessons: [testing, binary-search, trees]
related_problems: []
rapid_fire_topics: [testing-and-git]
self_check:
  - question: What does a branch contain?
    answer: Only the ID of one commit. The commit leads to its parents, so the branch implies a history. Committing on the branch moves that ID to the new commit.
  - question: Why should you revert a bad commit on a shared branch instead of resetting past it?
    answer: Revert adds a new commit that undoes the change, so others can pull it normally. Reset moves the branch backward, and publishing that needs a forced push that removes commits others may already have.
  - question: Why do commit IDs change after a rebase?
    answer: A commit's ID is computed from its content, which includes its parent and snapshot. Rebase makes new commits on a new parent, and the old ones are left behind.
  - question: A bug appeared somewhere in the last 1,000 commits. How many tests does a bisect need, and what does it assume?
    answer: About 10, because each test halves the range. It assumes that the history went from good to bad once, and that you can test each chosen commit.
---

**Git** records snapshots of a project and the links between them, so you can work in parallel, review changes and go back.

Interviewers ask because every team uses it, and because the commands are easy to copy and risky to misunderstand. They want to know that you won't destroy a colleague's work.

## Intuition

A community kitchen keeps its recipes as text files. One cook tries cumin in the lentil soup while another scales it for a bigger crowd. Later the soup tastes of nothing but salt, and someone needs to know which change did that. Git handles all three: parallel work, combining it and searching the past.

The commands below ran with Git 2.47.1 in a throwaway repository. Your commit IDs will differ, because they include names and times.

## How it works

### Objects

Git stores **objects**, each named by a hash of its type and content (SHA-1 by default).

- A **blob** holds a file's bytes, without a name.
- A **tree** lists a folder: names, modes and the IDs of blobs and other trees.
- A **commit** holds one tree, its parent commits, author, committer and message.
- An **annotated tag** names another object with a message.

```bash
git cat-file -p HEAD
git cat-file -p 'HEAD^{tree}'
```

```text
tree e423c626548bc872729081fd3e987f94377a91d4
author Cook <cook@example.com> 1772366400 +0000
committer Cook <cook@example.com> 1772366400 +0000

add lentil soup

100644 blob bb851c2d3a99c547f3e9fbb93f40b044261518fc	soup.txt
```

A commit is a **snapshot**, not a list of changes. Git computes a diff by comparing two snapshots. An unchanged file costs no new blob: after a commit that added a bread recipe, `soup.txt` still had ID `bb851c2d...`.

### Branches and the index

A **branch** is a movable name for one commit. `HEAD` says where you are, usually by naming a branch:

```text
$ cat .git/HEAD
ref: refs/heads/main
```

When `HEAD` names a commit directly, it is **detached**: new commits belong to no branch until you create one.

A change travels through three places:

```text
working tree  --git add-->  index (next snapshot)  --git commit-->  repository
```

### Merge

A **merge** combines two lines of work, comparing both with their common ancestor. Here one branch added cumin and `main` used more lentils:

```text
*   33cb710 Merge branch 'spicy'
|\
| * f5f2434 add cumin
* | 88f7194 more lentils
|/
* d1cc47e add flatbread
* c376ff4 add lentil soup
```

The **merge commit** has two parents. If `main` had not moved, Git would by default only slide the name forward, a **fast-forward**.

When both sides change the same line differently, you get a **conflict**:

```text
<<<<<<< HEAD
water 5 l
=======
water 7 l
>>>>>>> thin
```

Edit the file to what it should say, remove the markers, then `git add` it and `git merge --continue`. `git merge --abort` gives up. A merge without conflicts can still be wrong, so run the tests.

### Rebase

A **rebase** replays your commits on another base. A branch with one commit, `add rice`, was rebased after `main` gained a commit:

```text
before:  6e58ca0 add rice     on top of 807f9d7
after:   2607079 add rice     on top of 3abbae3 add serving note
```

The ID changed, because it is a new commit. History reads as a straight line, but it no longer shows when the work branched. In a conflict during a rebase, the `HEAD` side is the base that you are moving onto, not your work. Don't rebase commits that others have built on, unless you have agreed it with them.

Which should you choose? Merge keeps what happened and never rewrites. Rebase gives a tidy series to review. Follow the team's rule.

### Remotes

`git fetch` downloads commits and updates names such as `origin/main`, without touching your branch. `git pull` fetches and then merges or rebases. When a colleague pushed first, your push is rejected:

```text
! [rejected]        main -> main (fetch first)
```

Integrate, with `git pull --rebase` or a merge, and push again. If you must overwrite your own rebased branch, `--force-with-lease` refuses when the remote differs from what you last fetched. It protects less if a tool fetches in the background.

### Undo safely

| Goal | Command | What you can lose |
|---|---|---|
| Discard unstaged edits to a file | `git restore soup.txt` | Those edits, for good |
| Unstage, keeping the edit | `git restore --staged soup.txt` | Nothing in your files |
| Redo the last commit, keep changes staged | `git reset --soft HEAD~1` | Nothing |
| Redo it, keep changes unstaged | `git reset HEAD~1` | What was staged but differs from the file |
| Drop the commit and all uncommitted changes to tracked files | `git reset --hard HEAD~1` | Uncommitted work |
| Undo a published commit | `git revert HEAD` | Nothing: it adds an opposite commit |

The **reflog** records where `HEAD` and branches have pointed in your repository:

```text
$ git reflog -3
2607079 HEAD@{0}: reset: moving to HEAD~1
9c56124 HEAD@{1}: commit: add pepper
2607079 HEAD@{2}: reset: moving to HEAD~1
```

`git reset --hard 'HEAD@{1}'` brought the pepper commit back. This works for commits, until their entries expire: by default after 30 days for commits that the branch can no longer reach. It can't restore edits that were never committed or staged. Before anything risky, commit, or run `git branch backup`.

### Find the bad commit

`git bisect` does a [binary search](/learn/binary-search) through history. The soup file should say `salt 30 g`, and 15 commits after the version tagged `good`, it doesn't:

```bash
git bisect start
git bisect bad HEAD
git bisect good good
git bisect run grep -q '^salt 30 g$' soup.txt
git bisect reset
```

`run` treats exit code 0 as good and 1 to 127 as bad, except 125, which skips a commit that can't be tested. After testing four commits it reported:

```text
52a469f997970fe0ab07e813850dccea609e5593 is the first bad commit
    tidy the soup file
```

A misleading message, found in four tests. `git log -S'salt 300' -- soup.txt` or `git blame soup.txt` can answer narrower questions about one line.

## Cost

A commit stores new objects only for what changed, plus the trees above it. Git also packs objects and stores many as differences to save space, which doesn't change the model. A bisect over n candidate commits needs about log₂ n tests, so the time that one test takes matters more than n.

## Common mistakes

- **Committing a secret and then deleting it.** It stays in history. Revoke it first, then clean the history.
- **`git push --force` on a shared branch.**
- **Huge commits that mix a refactoring with a fix**, so that bisect and review can't separate them.
- **Assuming that `.gitignore` removes a tracked file.** It only affects untracked ones. `git rm --cached` stops tracking it.

## When to use it

Commit small changes that each work on their own, with a message that says why. Use a short-lived branch per change. Keep large generated files out of the repository, since every version stays in history.

Before a command that rewrites or discards, ask two questions: has anyone else seen these commits, and is anything here not committed?
