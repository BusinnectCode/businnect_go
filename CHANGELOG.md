# Changelog

## 0.1.1

- `Delete` and `Vote` now send the post id in the address, as the server expects. In 0.1.0 both calls failed.
- Published articles are read through the public route, and the category names match the server. `UPDATE` and `NEWS` never existed there and are gone.
- New: `Blog`, `File`, `Chat`, `Webhook` and `Account`.
- New post fields: tags, polls, AMAs, links, promotion and AI labels, and language.
- Comments are no longer turned off when `AllowComments` is left out. Your account setting decides, and `DisableComments` turns them off.
- Errors are `*ApiError` with the status and the response body. The text is the same as before.

## 0.1.0

Posts, comments, votes and published articles.
