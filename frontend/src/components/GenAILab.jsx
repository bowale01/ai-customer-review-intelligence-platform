// GenAI Lab — Domain 2 & 3 Interactive Demo
// Covers: tokens, prompting techniques, RAG, hallucination, FM lifecycle
import React, { useState } from 'react'

const TECHNIQUES = [
  {
    id: 'zero-shot',
    name: 'Zero-Shot',
    domain: '3.2',
    description: 'No examples given. Model uses only its training knowledge.',
    cost: 'Cheapest',
    accuracy: 'Good',
    prompt: (text) => `Classify this review sentiment as POSITIVE, NEGATIVE, or NEUTRAL.\n\nReview: "${text}"\n\nSentiment:`,
    mockOutput: (text) => {
      const lower = text.toLowerCase()
      if (lower.includes('great') || lower.includes('love') || lower.includes('amazing')) return 'POSITIVE'
      if (lower.includes('broke') || lower.includes('terrible') || lower.includes('bad')) return 'NEGATIVE'
      return 'NEUTRAL'
    }
  },
  {
    id: 'few-shot',
    name: 'Few-Shot',
    domain: '3.2',
    description: '3-5 examples provided. Model learns the exact format you want.',
    cost: 'Medium',
    accuracy: 'Better',
    prompt: (text) => `Examples:\n"Amazing product!" → POSITIVE\n"Broke after 2 days" → NEGATIVE\n"It's okay" → NEUTRAL\n\nClassify: "${text}" →`,
    mockOutput: (text) => {
      const lower = text.toLowerCase()
      if (lower.includes('great') || lower.includes('love') || lower.includes('amazing')) return 'POSITIVE (confidence: high)'
      if (lower.includes('broke') || lower.includes('terrible') || lower.includes('bad')) return 'NEGATIVE (confidence: high)'
      return 'NEUTRAL (confidence: medium)'
    }
  },
  {
    id: 'chain-of-thought',
    name: 'Chain-of-Thought',
    domain: '3.2',
    description: 'Model reasons step-by-step before answering. Best for complex analysis.',
    cost: 'Most expensive (3x tokens)',
    accuracy: 'Best',
    prompt: (text) => `Analyze step by step:\n1. Positive aspects:\n2. Negative aspects:\n3. Overall tone:\n4. Final verdict:\n\nReview: "${text}"`,
    mockOutput: (text) => {
      const lower = text.toLowerCase()
      const hasPos = lower.includes('great') || lower.includes('love') || lower.includes('good')
      const hasNeg = lower.includes('broke') || lower.includes('bad') || lower.includes('issue')
      return `1. Positive aspects: ${hasPos ? 'Customer mentions quality and satisfaction' : 'None identified'}\n2. Negative aspects: ${hasNeg ? 'Reports product issues or dissatisfaction' : 'None identified'}\n3. Overall tone: ${hasPos && hasNeg ? 'Mixed' : hasPos ? 'Positive' : 'Negative'}\n4. Final verdict: ${hasPos && hasNeg ? 'MIXED' : hasPos ? 'POSITIVE' : 'NEGATIVE'}`
    }
  },
  {
    id: 'rag',
    name: 'RAG',
    domain: '3.1',
    description: 'Retrieves relevant documents first, then generates grounded answer. Reduces hallucination.',
    cost: 'Medium + vector search',
    accuracy: 'Most accurate (grounded)',
    prompt: (text) => `[Retrieved docs: return_policy.txt, product_specs.txt]\n\nUsing ONLY the retrieved documents, answer: "${text}"`,
    mockOutput: () => `Based on our return policy (retrieved document): You can return any product within 30 days for a full refund. Defective products qualify for 90-day returns with free return shipping.\n\n[Grounding score: 0.94 | Hallucination risk: LOW]`
  },
]

const RAG_DEMO = {
  question: "What is the return policy for a broken headphone?",
  retrieved: [
    { source: "return_policy.txt", content: "Products can be returned within 30 days. Defective items qualify for 90-day returns with free shipping." },
    { source: "warranty.txt", content: "1-year manufacturer warranty covers defects in materials and workmanship." }
  ],
  answer: "Based on our return policy, you can return a defective headphone within 90 days for a full refund or replacement. Return shipping is covered for defective items. Additionally, the product comes with a 1-year manufacturer warranty.",
  groundingScore: 0.94,
  hallucinationRisk: "low"
}

function GenAILab() {
  const [selectedTechnique, setSelectedTechnique] = useState('zero-shot')
  const [reviewText, setReviewText] = useState('The battery dies after 4 hours but the sound quality is incredible.')
  const [result, setResult] = useState(null)
  const [showRAG, setShowRAG] = useState(false)
  const [tokenDemo, setTokenDemo] = useState(false)

  const technique = TECHNIQUES.find(t => t.id === selectedTechnique)

  const runDemo = () => {
    const output = technique.mockOutput(reviewText)
    const promptText = technique.prompt(reviewText)
    const tokens = Math.ceil(promptText.length / 4)
    setResult({
      output,
      prompt: promptText,
      tokens,
      cost: (tokens * 0.000003).toFixed(6),
    })
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="bg-gradient-to-r from-purple-600 to-indigo-600 rounded-xl p-6 text-white">
        <h2 className="text-xl font-bold">🧪 GenAI Lab — Domains 2 & 3</h2>
        <p className="text-purple-100 mt-1 text-sm">
          Interactive demos for prompt engineering, RAG, tokens, and FM concepts
        </p>
      </div>

      {/* Token Explainer */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <div className="flex items-center justify-between mb-3">
          <h3 className="text-sm font-semibold text-gray-700">🪙 Token-Based Pricing (Domain 2.1)</h3>
          <button onClick={() => setTokenDemo(!tokenDemo)} className="text-xs text-indigo-600 hover:underline">
            {tokenDemo ? 'Hide' : 'Show demo'}
          </button>
        </div>
        <p className="text-xs text-gray-500 mb-3">
          LLMs charge per token. 1 token ≈ 4 characters ≈ ¾ of a word. Every prompt + response costs money.
        </p>
        {tokenDemo && (
          <div className="grid grid-cols-3 gap-3">
            {[
              { model: 'Claude 3 Haiku', input: '$0.00025/1K', output: '$0.00125/1K', use: 'Simple tasks' },
              { model: 'Claude 3 Sonnet', input: '$0.003/1K', output: '$0.015/1K', use: 'Balanced' },
              { model: 'Claude 3 Opus', input: '$0.015/1K', output: '$0.075/1K', use: 'Complex reasoning' },
            ].map(m => (
              <div key={m.model} className="p-3 bg-purple-50 rounded-lg border border-purple-100 text-xs">
                <p className="font-semibold text-purple-800">{m.model}</p>
                <p className="text-gray-600 mt-1">Input: {m.input}</p>
                <p className="text-gray-600">Output: {m.output}</p>
                <p className="text-purple-600 mt-1 font-medium">{m.use}</p>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Prompt Engineering Demo */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <h3 className="text-sm font-semibold text-gray-700 mb-4">⚡ Prompt Engineering Techniques (Domain 3.2)</h3>

        {/* Technique Selector */}
        <div className="grid grid-cols-2 md:grid-cols-4 gap-2 mb-4">
          {TECHNIQUES.map(t => (
            <button
              key={t.id}
              onClick={() => { setSelectedTechnique(t.id); setResult(null) }}
              className={`p-3 rounded-lg border text-left transition-colors ${
                selectedTechnique === t.id
                  ? 'bg-indigo-50 border-indigo-300'
                  : 'bg-gray-50 border-gray-200 hover:border-indigo-200'
              }`}
            >
              <p className="text-xs font-semibold text-gray-800">{t.name}</p>
              <p className="text-xs text-gray-400 mt-0.5">Domain {t.domain}</p>
              <span className={`text-xs mt-1 inline-block px-1.5 py-0.5 rounded-full ${
                t.cost === 'Cheapest' ? 'bg-green-100 text-green-700' :
                t.cost === 'Medium' || t.cost.includes('Medium') ? 'bg-yellow-100 text-yellow-700' :
                'bg-red-100 text-red-700'
              }`}>{t.cost}</span>
            </button>
          ))}
        </div>

        {/* Description */}
        <div className="p-3 bg-blue-50 rounded-lg border border-blue-100 mb-4">
          <p className="text-xs text-blue-700"><strong>{technique.name}:</strong> {technique.description}</p>
        </div>

        {/* Input */}
        <textarea
          value={reviewText}
          onChange={e => { setReviewText(e.target.value); setResult(null) }}
          className="w-full p-3 text-sm border border-gray-200 rounded-lg resize-none focus:outline-none focus:ring-2 focus:ring-indigo-300"
          rows={3}
          placeholder="Enter a review to analyze..."
        />

        <button
          onClick={runDemo}
          className="mt-3 px-5 py-2 bg-indigo-600 text-white text-sm font-medium rounded-lg hover:bg-indigo-700 transition-colors"
        >
          Run {technique.name} →
        </button>

        {/* Result */}
        {result && (
          <div className="mt-4 space-y-3">
            <div className="p-3 bg-gray-50 rounded-lg border border-gray-200">
              <p className="text-xs font-medium text-gray-500 mb-1">Prompt sent to model:</p>
              <pre className="text-xs text-gray-700 whitespace-pre-wrap font-mono">{result.prompt}</pre>
            </div>
            <div className="p-3 bg-green-50 rounded-lg border border-green-200">
              <p className="text-xs font-medium text-green-600 mb-1">Model output:</p>
              <pre className="text-xs text-gray-800 whitespace-pre-wrap">{result.output}</pre>
            </div>
            <div className="flex gap-4 text-xs text-gray-500">
              <span>~{result.tokens} tokens used</span>
              <span>•</span>
              <span>Estimated cost: ${result.cost}</span>
              <span>•</span>
              <span>Accuracy: {technique.accuracy}</span>
            </div>
          </div>
        )}
      </div>

      {/* RAG Demo */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <div className="flex items-center justify-between mb-3">
          <div>
            <h3 className="text-sm font-semibold text-gray-700">📚 RAG — Retrieval Augmented Generation (Domain 3.1)</h3>
            <p className="text-xs text-gray-400 mt-0.5">Grounds LLM answers in real documents. Reduces hallucination.</p>
          </div>
          <button
            onClick={() => setShowRAG(!showRAG)}
            className="px-4 py-1.5 bg-purple-600 text-white text-xs font-medium rounded-lg hover:bg-purple-700"
          >
            {showRAG ? 'Hide' : 'Show RAG flow'}
          </button>
        </div>

        {showRAG && (
          <div className="space-y-3">
            <div className="p-3 bg-gray-50 rounded-lg border border-gray-200">
              <p className="text-xs font-medium text-gray-600">❓ User Question:</p>
              <p className="text-sm text-gray-800 mt-1">{RAG_DEMO.question}</p>
            </div>

            <div className="flex items-center gap-2 text-xs text-gray-400">
              <div className="flex-1 h-px bg-gray-200" />
              <span>Step 1: Embed question → search vector DB</span>
              <div className="flex-1 h-px bg-gray-200" />
            </div>

            <div className="space-y-2">
              <p className="text-xs font-medium text-gray-600">📄 Retrieved Documents:</p>
              {RAG_DEMO.retrieved.map((doc, i) => (
                <div key={i} className="p-2 bg-blue-50 rounded border border-blue-100">
                  <p className="text-xs font-mono text-blue-600">{doc.source}</p>
                  <p className="text-xs text-gray-700 mt-0.5">{doc.content}</p>
                </div>
              ))}
            </div>

            <div className="flex items-center gap-2 text-xs text-gray-400">
              <div className="flex-1 h-px bg-gray-200" />
              <span>Step 2: Inject docs into prompt → LLM generates grounded answer</span>
              <div className="flex-1 h-px bg-gray-200" />
            </div>

            <div className="p-3 bg-green-50 rounded-lg border border-green-200">
              <p className="text-xs font-medium text-green-600">✅ Grounded Answer:</p>
              <p className="text-sm text-gray-800 mt-1">{RAG_DEMO.answer}</p>
              <div className="flex gap-4 mt-2 text-xs">
                <span className="text-green-600">Grounding: {(RAG_DEMO.groundingScore * 100).toFixed(0)}%</span>
                <span className="text-green-600">Hallucination risk: {RAG_DEMO.hallucinationRisk.toUpperCase()}</span>
              </div>
            </div>

            <div className="p-3 bg-red-50 rounded-lg border border-red-200">
              <p className="text-xs font-medium text-red-600">❌ Without RAG (hallucination risk):</p>
              <p className="text-xs text-gray-600 mt-1 italic">
                "You can return the product within 60 days..." (WRONG — model guessed from training data)
              </p>
            </div>
          </div>
        )}
      </div>

      {/* FM Lifecycle */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <h3 className="text-sm font-semibold text-gray-700 mb-4">🔄 Foundation Model Lifecycle (Domain 2.1)</h3>
        <div className="flex flex-wrap gap-2">
          {[
            { step: '1', name: 'Data Selection', detail: 'Curate training corpus (web, books, code)' },
            { step: '2', name: 'Pre-training', detail: 'Train on billions of tokens (weeks, $millions)' },
            { step: '3', name: 'Fine-tuning', detail: 'Adapt to specific domain/task (RLHF, instruction tuning)' },
            { step: '4', name: 'Evaluation', detail: 'ROUGE, BLEU, BERTScore, human eval' },
            { step: '5', name: 'Deployment', detail: 'Managed API (Bedrock) or self-hosted' },
            { step: '6', name: 'Feedback', detail: 'User feedback → continuous improvement' },
          ].map(s => (
            <div key={s.step} className="flex items-start gap-2 p-3 bg-gray-50 rounded-lg border border-gray-100 flex-1 min-w-40">
              <span className="w-6 h-6 bg-indigo-600 text-white rounded-full flex items-center justify-center text-xs font-bold flex-shrink-0">
                {s.step}
              </span>
              <div>
                <p className="text-xs font-semibold text-gray-800">{s.name}</p>
                <p className="text-xs text-gray-500 mt-0.5">{s.detail}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}

export default GenAILab
