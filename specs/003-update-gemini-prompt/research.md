# Research: Update Gemini API Prompt

## Prompt Simplification

**Decision**: Change the prompt from "Descreva esta imagem em detalhes, em português." to "Fale sobre esta imagem".

**Rationale**: 
- User request for a simpler instruction.
- "Fale sobre esta imagem" is a natural and direct instruction in Portuguese.
- Gemini is highly capable of understanding context and will likely maintain descriptive quality even with a shorter prompt.
- Shorter prompts can sometimes lead to more natural, less "robotic" responses.

**Alternatives Considered**:
- "Descreva esta imagem": Rejected in favor of the user's specific request.
- Keeping the language instruction ("... em português"): Rejected as the prompt itself is in Portuguese, which typically guides the model to respond in the same language. If the model starts responding in English, this can be revisited.

## Impact on Existing Tests

**Decision**: Update `tests/unit/gemini_test.go` and `tests/integration/label_fetch_test.go` if they verify the exact prompt.

**Rationale**: Ensuring tests reflect the new behavior is critical for preventing regressions and maintaining a valid test suite.

**Findings**:
- `src/gemini/client.go` uses the hardcoded string.
- `tests/unit/gemini_test.go` and `tests/integration/label_fetch_test.go` use mocks, but let's check if they verify the prompt text.
