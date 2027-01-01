---
id: lesson-102
slug: git
title: Git
section: core-cs
order: 13
summary: Understand commits and branches as objects and pointers, then merge, rebase, undo and search history safely.
minutes: 10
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

Interviewers ask because its commands are easy to copy and risky to misunderstand.

## Intuition

A community kitchen keeps its recipes as text files. One cook tries cumin in the lentil soup while another scales it for a bigger crowd. Later the soup tastes of nothing but salt, and someone needs to know which change did that.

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

`git commit -a` stages changes to tracked files, never new ones.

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

Edit the file to what it should say, remove the markers, then `git add` it and `git merge --continue`. A merge without conflicts can still be wrong, so run the tests.

`git merge --abort` gives up. Here it kept the unstaged edits and untracked files made before the merge, and threw away everything staged during it, including an edit to an unrelated file. A merge that has to combine histories doesn't start while you have staged changes. Commit or stash before you merge.

### Rebase

A **rebase** replays your commits on another base. A branch with one commit, `add rice`, was rebased after `main` gained a commit:

```text
before:  6e58ca0 add rice     on top of 807f9d7
after:   2607079 add rice     on top of 3abbae3 add serving note
```

The ID changed, because it is a new commit. History reads as a straight line, but it no longer shows when the work branched. In a conflict during a rebase, the `HEAD` side is the base that you are moving onto, not your work. Don't rebase commits that others have built on, unless you have agreed it with them.

Merge keeps what happened. Rebase gives a tidy series to review. Follow the team's rule.

### Remotes

`git fetch` downloads commits and updates names such as `origin/main`, without touching your branch. `git pull` fetches and then integrates. If both sides have new commits and you haven't chosen merge or rebase, by option or setting, Git 2.47 stops and asks. When a colleague pushed first, your push is rejected:

```text
! [rejected]        main -> main (fetch first)
```

Integrate, with `git pull --rebase` or `git pull --no-rebase` (a merge), and push again. If you must overwrite your own rebased branch, `--force-with-lease` refuses when the remote branch differs from your `origin/...` name. A tool that fetches in the background updates that name, so the check can pass for commits that you never saw. Add `--force-if-includes`, which also refuses unless you have integrated what was fetched.

### Undo safely

Before a command that undoes something, ask what happens to three kinds of work: an unstaged edit, a staged edit and an untracked file.

| Goal and command | Unstaged edit | Staged edit | Untracked file |
|---|---|---|---|
| Discard a file's unstaged edits: `git restore soup.txt` | Lost, in that file | Kept | Kept |
| Unstage a file: `git restore --staged soup.txt` | Kept | Unstaged | Kept |
| Drop the last commit, keep its changes staged: `git reset --soft HEAD~1` | Kept | Kept | Kept |
| Drop it, keep its changes unstaged: `git reset HEAD~1` | Kept | Unstaged | Kept |
| Drop it and its changes, keep your own: `git reset --keep HEAD~1` | Kept | Unstaged | Kept |
| Drop it and throw away your work: `git reset --hard HEAD~1` | **Lost** | **Lost** | Kept, or **overwritten** |
| Undo a published commit: `git revert HEAD` | Kept | Refuses to run | Kept |
| Set work aside and bring it back: `git stash -u`, `git stash pop --index` | Restored | Restored | Restored |

The fine print:

- **A staged version that differs from the file** is lost when you unstage or reset it. The reflog can't restore it. At most, `git fsck` lists it as a dangling blob, without a file name.
- **`reset --hard` overwrites an untracked file** when the target commit has a file of that name, without asking. Commit first, or run `git stash -u`. If the stashed file can't return because that name is now taken, Git keeps the stash entry.
- **`reset --keep` and `revert` refuse** rather than overwrite: when a file that they must change has uncommitted edits, or an untracked file is in the way.
- **Plain `git stash`** leaves untracked files where they are, and `pop` without `--index` brings staged edits back unstaged.
- **A merge commit** needs `git revert -m 1`, where 1 names the parent whose side you keep. Merging the same branch again later doesn't bring the reverted changes back.

The **reflog** records where `HEAD` and branches have pointed in your repository:

```text
$ git reflog -3
2607079 HEAD@{0}: reset: moving to HEAD~1
9c56124 HEAD@{1}: commit: add pepper
2607079 HEAD@{2}: reset: moving to HEAD~1
```

To recover the pepper commit, give it a name:

```bash
git branch rescue 'HEAD@{1}'
```

That changes no file and nothing staged. Then look at it, and merge it or copy it with `git cherry-pick rescue`, which adds the commit's change as a new commit. Cherry-pick keeps unstaged edits and untracked files, and refuses to run over staged edits. `git reset --hard 'HEAD@{1}'` also brings the commit back, but erases every uncommitted edit, so use it only in a clean working tree.

The reflog helps with commits until their entries expire: by default after 30 days for commits that the branch can no longer reach. A `git branch backup` before something risky saves commits, not uncommitted work.

### Find the bad commit

`git bisect` does a [binary search](/learn/binary-search) through history. The soup file should say `salt 30 g`, and 15 commits after the version tagged `good`, it doesn't:

```bash
git bisect start
git bisect bad HEAD
git bisect good good
git bisect run grep -q '^salt 30 g$' soup.txt
git bisect reset
```

`run` treats exit code 0 as good and 1 to 127 as bad, except 125, which skips a commit that can't be tested. Any other code stops the run. After testing four commits it reported:

```text
52a469f997970fe0ab07e813850dccea609e5593 is the first bad commit
    tidy the soup file
```

`git log -S'salt 300' -- soup.txt` or `git blame soup.txt` can answer narrower questions about one line.

## Cost

A commit stores new objects only for what changed, plus the trees above it. A bisect over n candidate commits needs about log₂ n tests, so the time that one test takes matters more than n.

## Common mistakes

- **Committing a secret and then deleting it.** It stays in history. Revoke it first, then clean the history.
- **`git push --force` on a shared branch.**
- **Huge commits that mix a refactoring with a fix**, so that bisect and review can't separate them.
- **Assuming that `.gitignore` removes a tracked file.** It only affects untracked ones. `git rm --cached` stops tracking a file and leaves your copy, but the commit records a deletion: a colleague's pull removes their copy, or stops if they have edited it. Tell them to save it first.

## When to use it

Commit small changes that each work on their own, on short-lived branches. Keep large generated files out, since every version stays in history.

Before a command that rewrites or discards, ask two questions: has anyone else seen these commits, and is anything here not committed?
