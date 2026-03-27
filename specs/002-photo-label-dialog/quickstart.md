# Guia Rápido: Botão e Janela de Descrição de Foto

## Pré-requisitos
- **Go 1.22+**
- **Chave de API do Google AI Studio** (Configurada como a variável de ambiente `GOOGLE_API_KEY`).

## Configuração
1. Clone o repositório e navegue até o diretório raiz.
2. Instale as dependências:
   ```bash
   go mod tidy
   ```
3. Exporte sua Chave de API:
   ```bash
   export GOOGLE_API_KEY=sua_chave_aqui
   ```

## Desenvolvimento
1. Execute a aplicação:
   ```bash
   go run src/main.go
   ```
2. Abra uma imagem no visualizador.
3. Clique no botão de sobreposição transparente no canto inferior da imagem.
4. Se um arquivo `.label` existir (ex: `imagem.jpg` -> `imagem.label`), seu conteúdo será mostrado em uma janela flutuante.
5. Caso contrário, clique em "Load from Internet" para buscar a descrição via Gemini.

## Verificação
- **Testes Unitários**: Execute `go test ./tests/unit/...`
- **Verificação Manual**:
  - Abra uma imagem sem um arquivo `.label`.
  - Clique no botão e confirme que a opção "Load from Internet" está disponível.
  - Clique em "Load from Internet" e verifique se a janela é atualizada com a descrição.
  - Verifique se um novo arquivo `.label` foi criado no diretório.
