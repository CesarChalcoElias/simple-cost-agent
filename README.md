# Cost Estimation Agent

Cost Estimation Agent helps users estimate LLM inference costs through a conversation. Users describe their input and output token usage, name a model, and get a cost calculation based on the model catalog.

## Architecture

The diagram shows the intended agent architecture.

![Cost Estimation Agent architecture](img/agent-architecture.png)

## Components

- **User:** submits messages and receives responses.
- **Main Agent:** interprets requests, selects pricing tools, and uses DeepSeek to generate responses.
- **Session History:** retains conversation turns associated with a user and session.
- **Tools:** `get_model_price` returns catalog prices; `calculate_cost` computes input, output, and total costs.
- **Pricing Catalog:** provides example prices for supported models.
- **Guardrails:** L1 validates inputs, tool arguments, supported models, and non-negative token counts. L2 checks topic relevance and grounds cost responses in tool results.
