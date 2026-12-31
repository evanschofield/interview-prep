---
id: lesson-111
slug: communicating-while-coding
title: Communicating while coding
section: interview
order: 2
summary: Ask useful questions, explain decisions without narrating keystrokes, use hints well and find your own bugs while someone watches.
minutes: 7
has_code: false
related_lessons: [problem-solving-method, how-interview-rounds-work]
related_problems: [shortest-return, seat-holds]
rapid_fire_topics: [interview-skills]
self_check:
  - question: What is the difference between narrating and explaining? Give an example of each for a loop over a sorted list.
    answer: Narrating repeats what the screen shows, such as "now I write for, now I write the variable". Explaining gives the reason, such as "one pass is enough because the list is sorted, so older entries never come back".
  - question: You're stuck. What can you say that helps an interviewer help you?
    answer: Say what you're trying to do, what you know, and the exact point where it fails, with a small example. Then ask a narrow question or say what you'll try next.
  - question: In the book drop code, which input shows that the check after the loop is needed, and why?
    answer: With k = 3 and returns at minutes 0, 10 and 70, the loop counts one emptying and leaves one book in the bin. That book is emptied later, so the correct total is two.
  - question: You want several minutes of quiet to think. What do you do?
    answer: Say so, and say what you're thinking about. For example, "I'd like two minutes to work this example on paper, then I'll tell you what I found."
---

An interviewer can't see your reasoning unless you show it. **Thinking aloud** means saying enough about your decisions that the other person can follow them, check them and help.

It matters because a coding interview is partly a work conversation. Google's [interview tips](https://www.google.com/about/careers/applications/interview-tips/) say that interviewers look at your thought process and encourage you to ask for clarification. Other interviewers weigh it differently. The [problem-solving method](/learn/problem-solving-method) gives you the steps, and this lesson is about what you say during them.

## Intuition

Compare two candidates at the same moment.

> **Weak:** "Okay, so for, t in times, if, hmm, count plus equals one."
>
> **Better:** "Each book either joins the current bin or starts a new one. So I only need to remember how many books the current bin holds and when it got its first one."

The first one reads the screen aloud. The second states a claim that the interviewer can accept or challenge before any code exists.

## A worked conversation

The task: a library empties its book drop when the bin holds `k` books, or when the oldest book in it has waited 60 minutes. You get the return times in minutes. Count the emptyings.

### Clarifying questions

Ask what would change your code. "Is this important?" asks the interviewer to do your thinking. These are better:

> "Are the times in order?" *Yes.*
>
> "A book arrives at exactly minute 60 after the oldest. Does it join that bin?" *No, the bin is emptied first.*
>
> "Some books may still be in the bin after the last return. Do they count as one more emptying?" *Yes.*

Then repeat the rules in one sentence. A wrong assumption takes seconds to fix now, and much longer after you've written the code.

### When you're stuck

Suppose you count full bins and 60-minute limits separately, and the two counts disagree with your example.

> **Weak:** "I don't get it." (long silence)
>
> **Better:** "I'm counting the two rules separately, and that double counts. When a bin fills up, its 60-minute limit should disappear, and my version doesn't know that. I want one record of the current bin."

The better version gives the goal, the failure and a next step. If you have no next step, say so and ask a narrow question: "I can handle each rule alone. Could we look at how they interact?"

### Using a hint

The interviewer says, "Which books does the 60-minute clock care about?"

> **Weak:** "Right, right." (keeps typing the old idea)
>
> **Better:** "Only the books in the bin now, and only the oldest of them. So when I empty the bin, for either reason, I forget that time. With returns at 0 and 10 and `k` of 2, the bin fills at minute 10, and nothing happens at minute 60."

Restate the hint, apply it to an example, then continue. A hint is information about the problem, and using it well shows how you'd work with a colleague.

### Finding your own bug

You write this:

```text
for each time t:
    if the bin has books and t >= first + 60:  count it, empty the bin
    if the bin is empty:                       first = t
    add the book
    if the bin holds k books:                  count it, empty the bin
return count
```

Before you announce that it works, trace a case that attacks one rule. Say the state, not the syntax:

> "`k` is 3, returns at 0, 10, 70. At 0 the bin has one book, `first` is 0. At 10 it has two. At 70 the limit has passed, so the count is 1 and the new bin holds one book. The loop ends and I return 1. But that book is still waiting, so the answer is 2. I need to count a non-empty bin after the loop."

Add one line after the loop: if the bin has books, count it. Then say the cost: one pass, so O(n) time and O(1) extra space, given sorted input.

## Editors, video and silence

Ask early which editor you'll use and whether it runs code. In a shared editor without a run button, traces like the one above are your tests. On video, share the right window, and say when you switch to notes or paper, if those are allowed.

Silence is fine when it has a label. "Let me think about the boundary for a minute" tells the other person not to worry. Then think, and report back what you found, even if the answer is "nothing yet".

If the interviewer talks while you think, stop and listen. They may be redirecting you.

## If talking while solving is hard for you

**Anxiety.** Being watched affects people. In a [2020 experiment](https://par.nsf.gov/biblio/10196170), 48 computer science students were given one whiteboard problem. Those who had to talk while a proctor watched did much worse than those who worked alone. It's a small study that changed watching and talking together, so don't read it as a rule about you. As advice: rehearse out loud, keep the step list on paper, and prepare one sentence for a blank moment, such as "I'll go back to the example."

**Another first language.** Short sentences are enough. "Input is sorted. I keep the first time." Ask to have a question repeated or typed, and confirm it in your own words. Learn the few words your examples need, such as *boundary*, *duplicate* and *overwrite*.

**Disability or health condition.** You can ask for adjustments, such as captions, breaks, more time or the questions in writing. Ask as soon as you know you need them, because some take time to arrange. In the United States, the Americans with Disabilities Act generally requires private employers with 15 or more employees, and state and local governments, to provide reasonable accommodation for job interviews, unless it causes undue hardship ([EEOC guidance](https://www.eeoc.gov/laws/guidance/job-applicants-and-ada)). In Great Britain, the Equality Act 2010 covers interview arrangements ([GOV.UK](https://www.gov.uk/rights-disabled-person/employment)), and employers must make reasonable adjustments, which can include changes to the recruitment process ([GOV.UK](https://www.gov.uk/reasonable-adjustments-for-disabled-workers)). Elsewhere, check your local law. This is general information, not legal advice.

## The cost: time

Talking takes minutes that you also need for code. For a 45-minute problem, one possible plan is 5 minutes of questions and examples, 10 for the idea, 20 for code and 10 for testing. Treat it as a starting point. Say less while you type routine lines, and more at decisions.

## Common mistakes

- **Asking a list of questions from memory** that don't affect this problem.
- **Saying "this is easy"** before you've tested it.
- **Defending a wrong line** when the interviewer points at it. Trace it with them.
- **Apologizing again and again.** Fix the problem and move on.

## When to say less

Talk less when the interviewer asks for quiet, in an automatic assessment where nobody listens, and in a take-home, where comments and a short note do this job.

## Practice alone

Open [Shortest return](/problems/shortest-return) or [Seat holds](/problems/seat-holds). Switch on the timer in the editor settings. Record yourself, or speak to the empty room. Trace one custom input aloud before you press Run. If you're stuck, press Help Me, then restate the hint and apply it to an example before you edit. Until you solve a problem or view its solutions, the tutor is set up to guide you with questions rather than give the answer. It can be wrong, so test what it says.
