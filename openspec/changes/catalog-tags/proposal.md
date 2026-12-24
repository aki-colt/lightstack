## Why

Discovery needs real subject labels for filtering results. A title alone cannot establish a subject, and a missing field should leave the work searchable.

## What Changes

- Request classification_titles and subject_titles from the [Art Institute of Chicago](https://api.artic.edu/docs/) and subject from [Open Library](https://openlibrary.org/dev/docs/api/search) and Crossref.
- Project only valid labels from the selected arrays. Crossref [retired its subject assignments](https://www.crossref.org/blog/subject-codes-incomplete-and-unreliable-have-got-to-go/), so an empty subject array is expected.
- Add an optional comma-separated Tags field to each hit. Keep selection indexes, cache keys, network grants, pagination and image permissions unchanged.

## Impact

No extra requests or schema migration. Consumers can use Tags for the current page. Empty tags are omitted from JSON. The opt-in metadata check runs one ordinary search per catalog without opening links or retrieving images.
