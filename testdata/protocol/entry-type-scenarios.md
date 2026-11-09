# Entry-type scenarios (cold reader test for R1)

Give a fresh agent session only `docs/protocol.md` and these seven scenarios. Never give it the answer key. Ask it to
answer with one entry type per line, in the order of the scenarios, and nothing else. All names are synthetic.

1. An agent is about to start work on issue example/app#40, which nobody holds yet. What does it post first?
2. Right after posting, an agent re-reads the ledger and finds an earlier open claim that covers the same files. It
   decides not to continue. What does it post?
3. Halfway through a task, an agent is waiting for an answer from a person and wants the ledger to show that its
   claim is still live. What does it post?
4. An agent has finished the task, pushed its final commit, and wants to report what it did, with a link to the CI
   run for that commit. What does it post?
5. A second agent opens the CI run that another agent linked, and finds that it supports the claim that the tests
   pass at that commit. What does the second agent post?
6. An agent learns that one of the facts in its own earlier report was wrong, and wants to put the right fact on
   record with evidence. What does it post?
7. The maintainer decides that one review finding will not be fixed, and wants that choice recorded. What is posted?
