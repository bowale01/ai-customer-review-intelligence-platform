"""
Agentic AI Service — Amazon Bedrock Agents Integration

Demonstrates:
- Agentic AI: Autonomous planning, reasoning, and tool use
- Foundation Models: LLMs as the "brain" of the agent
- Multi-step reasoning: Agent decides what actions to take
- Tool use: Agent accesses external systems to gather information
- Goal-directed behavior: Agent works toward customer satisfaction

AI Concepts Covered:
- Task 1.1: Agentic AI, LLMs, GenAI (most advanced form)
- Task 1.2: Agentic AI use case (autonomous customer service)
- Task 1.3: Bedrock Agents deployment, managed service approach

Key Difference from Regular GenAI:
- Regular GenAI: Single prompt → single response (one-shot)
- Agentic AI: Goal → plan → execute steps → use tools → iterate → achieve goal
"""

import json

import boto3
from config.settings import settings


class AgenticService:
    """
    Autonomous AI agent that handles complex customer review scenarios.

    Agentic AI goes beyond simple generation:
    1. PLANNING: Decides what steps are needed to resolve an issue
    2. REASONING: Evaluates context and chooses appropriate actions
    3. TOOL USE: Accesses databases, APIs, and knowledge bases
    4. ITERATION: Adjusts approach based on intermediate results
    5. GOAL-DIRECTED: Works toward a defined objective (customer satisfaction)

    Example flow for a negative review:
    Agent receives: "Product broke after 2 days, terrible quality!"
    Agent thinks: "This is a product quality complaint. I should:
      1. Check the customer's order history
      2. Look up our return/replacement policy
      3. Check if this product has other quality complaints
      4. Draft an empathetic response with resolution options"
    Agent acts: Calls tools, gathers info, composes response
    """

    def __init__(self):
        self.bedrock_agent_client = boto3.client(
            "bedrock-agent-runtime",
            region_name=settings.AWS_REGION,
        )
        self.bedrock_client = boto3.client(
            "bedrock-runtime",
            region_name=settings.AWS_REGION,
        )

    def handle_review_autonomously(
        self,
        review_text: str,
        review_metadata: dict,
        agent_id: str = None,
        agent_alias_id: str = None,
    ) -> dict:
        """
        Let the agent autonomously handle a customer review.

        The agent will:
        1. Analyze the review sentiment and urgency
        2. Determine what information it needs
        3. Use tools to gather context
        4. Compose an appropriate response
        5. Suggest follow-up actions

        This is TRUE agentic behavior — the agent decides its own
        action sequence rather than following a fixed script.
        """
        if agent_id and agent_alias_id:
            # Use Bedrock Agent (fully managed agentic AI)
            return self._invoke_bedrock_agent(
                review_text, review_metadata, agent_id, agent_alias_id
            )
        else:
            # Simulate agentic behavior with prompt chaining
            return self._simulate_agentic_flow(review_text, review_metadata)

    def _invoke_bedrock_agent(
        self,
        review_text: str,
        metadata: dict,
        agent_id: str,
        agent_alias_id: str,
    ) -> dict:
        """
        Invoke a Bedrock Agent — AWS's managed agentic AI service.

        Bedrock Agents provide:
        - Automatic action planning
        - Knowledge base integration (RAG)
        - Tool/API calling
        - Session memory
        - Guardrails for safe responses
        """
        session_id = metadata.get("session_id", "default-session")

        response = self.bedrock_agent_client.invoke_agent(
            agentId=agent_id,
            agentAliasId=agent_alias_id,
            sessionId=session_id,
            inputText=f"""
A customer left the following review:
"{review_text}"

Product: {metadata.get('product_name', 'Unknown')}
Rating: {metadata.get('rating', 'N/A')}/5
Customer since: {metadata.get('customer_since', 'Unknown')}

Please analyze this review and compose an appropriate response.
If the review is negative, suggest resolution options.
""",
        )

        # Collect streaming response
        completion = ""
        for event in response["completion"]:
            if "chunk" in event:
                completion += event["chunk"]["bytes"].decode()

        return {
            "agent_response": completion,
            "session_id": session_id,
            "was_autonomous": True,
        }

    def _simulate_agentic_flow(self, review_text: str, metadata: dict) -> dict:
        """
        Simulate agentic behavior using prompt chaining.

        This shows the CONCEPT of agentic AI even without a deployed
        Bedrock Agent. The LLM acts as the "brain" making decisions
        at each step.

        Agentic Loop:
        1. Observe (read the review)
        2. Think (what should I do?)
        3. Act (call a tool or generate response)
        4. Observe result
        5. Repeat until goal achieved
        """
        # Step 1: Agent PLANS its approach
        plan = self._agent_plan(review_text, metadata)

        # Step 2: Agent GATHERS information (tool use simulation)
        context = self._agent_gather_context(review_text, metadata)

        # Step 3: Agent REASONS about the best response
        reasoning = self._agent_reason(review_text, plan, context)

        # Step 4: Agent GENERATES the final response
        response = self._agent_compose_response(review_text, reasoning, context)

        return {
            "agent_response": response,
            "plan": plan,
            "reasoning": reasoning,
            "context_gathered": context,
            "was_autonomous": True,
            "steps_taken": 4,
        }

    def _agent_plan(self, review_text: str, metadata: dict) -> str:
        """Agent decides what steps to take (planning phase)."""
        prompt = f"""You are an AI agent planning how to respond to a customer review.
Analyze the review and create a brief action plan (3-5 steps).

Review: "{review_text}"
Rating: {metadata.get('rating', 'N/A')}/5

What steps should you take to handle this review appropriately?
List your plan:"""

        return self._call_llm(prompt)

    def _agent_gather_context(self, review_text: str, metadata: dict) -> dict:
        """Agent uses tools to gather relevant information."""
        # In production, this would call actual APIs/databases
        # Simulating tool use for demonstration
        return {
            "product_avg_rating": 4.2,
            "similar_complaints_count": 15,
            "customer_lifetime_value": "high",
            "return_policy": "30-day full refund or replacement",
            "product_known_issues": ["battery life reported by 8% of customers"],
        }

    def _agent_reason(self, review_text: str, plan: str, context: dict) -> str:
        """Agent reasons about the best approach given all information."""
        prompt = f"""Based on your plan and the context gathered, reason about the best response strategy.

Review: "{review_text}"
Plan: {plan}
Context: {json.dumps(context)}

What is the best approach for responding? Consider:
- Customer sentiment and urgency
- Whether this is a known issue
- Customer value
- Available resolution options

Your reasoning:"""

        return self._call_llm(prompt)

    def _agent_compose_response(self, review_text: str, reasoning: str, context: dict) -> str:
        """Agent generates the final response based on its reasoning."""
        prompt = f"""Compose a customer service response based on your analysis.

Original Review: "{review_text}"
Your Reasoning: {reasoning}
Return Policy: {context.get('return_policy', 'Standard policy')}

Write a professional, empathetic response (under 150 words):"""

        return self._call_llm(prompt)

    def _call_llm(self, prompt: str) -> str:
        """Call the foundation model for reasoning/generation."""
        body = json.dumps({
            "anthropic_version": "bedrock-2023-05-31",
            "max_tokens": 512,
            "temperature": 0.4,
            "messages": [{"role": "user", "content": prompt}],
        })

        response = self.bedrock_client.invoke_model(
            modelId=settings.BEDROCK_MODEL_ID,
            body=body,
            contentType="application/json",
            accept="application/json",
        )

        response_body = json.loads(response["body"].read())
        return response_body["content"][0]["text"]
