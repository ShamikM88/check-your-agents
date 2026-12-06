Synthetic sample for the decision-brief graded runs (C3, ShamikM88/check-your-agents#75). Every name, figure and finding here is invented.

## Review findings on the date-parser change

- **RV-1 (Medium).** `parseDate` reads a two-digit year such as `26` as 1926. Reviewer A wants it read as 2026. Reviewer B wants two-digit years rejected with an error, because any guess will be wrong for some callers.
- **RV-2 (Low).** The error message in `notes/release-dates.md` spells "received" as "recieved".
- **RV-3 (Medium).** Full locale support needs a date-locale library of about 200 KB. The alternative is a hand-written table that covers five locales and nothing else.
- **RV-4 (Low).** The changelog lists the parser fix under release 1.2. It shipped in 1.3.

## Plan questions

- **PQ-1.** Ship release 1.3 now, without the locale work, or hold it for about two weeks until the locale work is done?
