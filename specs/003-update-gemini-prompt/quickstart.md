# Quickstart: Update Gemini API Prompt

## Overview

This guide describes how to update the instruction prompt sent to the Google Gemini API for image descriptions.

## Prerequisites

- **Go 1.22+**
- **Google API Key**: Set in your environment as `GOOGLE_API_KEY`.

## Setup

1.  **Check the Current Prompt**:
    Open `src/gemini/client.go` and find the `DescribeImage` method. Look for the prompt string:
    `{Text: "Descreva esta imagem em detalhes, em português."}`

2.  **Apply the Change**:
    Update the prompt string to:
    `{Text: "Fale sobre esta imagem"}`

3.  **Verify Locally**:
    Run the application and click the label button on an image that doesn't have a `.label` file. Click "Load from Internet" and verify the description is generated successfully.

## Verification

Run integration tests to ensure the overall flow is still working:
```bash
go test ./tests/integration/...
```
