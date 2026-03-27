# Data Model: Photo Label

## PhotoLabel Entity

Represents the textual description associated with a photograph.

### Fields
- **SourcePath**: `string` - Absolute path to the photo file.
- **LabelPath**: `string` - Absolute path to the corresponding `.label` file.
- **Content**: `string` - The text description of the photo.
- **IsLocal**: `boolean` - Indicates if the label was loaded from a local file.
- **IsFetched**: `boolean` - Indicates if the label was recently fetched from the API.

### Validation Rules
- **LabelPath**: Must match `SourcePath` with the extension replaced by `.label`.
- **Content**: Must not be empty after fetching from the API.

### State Transitions
1. **Initial**: Photo loaded, label existence checked.
2. **Local Found**: `IsLocal = true`, `Content` populated from file.
3. **Local Not Found**: `IsLocal = false`, `Content` is empty.
4. **Fetching**: Request sent to Gemini API.
5. **Fetched**: `IsFetched = true`, `Content` populated from API, `Content` saved to `LabelPath`.
6. **Error**: API fetch or file write failed.
