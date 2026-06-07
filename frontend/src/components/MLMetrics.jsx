import React from 'react'
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, RadarChart, PolarGrid, PolarAngleAxis, PolarRadiusAxis, Radar } from 'recharts'
import { modelMetrics } from '../data/mockData'

function MLMetrics() {
  const models = Object.entries(modelMetrics).map(([key, metrics]) => ({
    name: key.replace('_', ' ').replace(/\b\w/g, (c) => c.toUpperCase()),
    key,
    ...metrics,
  }))

  // Data for radar chart
  const radarData = [
    { metric: 'Accuracy', sentiment: modelMetrics.sentiment_classifier.accuracy * 100, spam: modelMetrics.spam_detector.accuracy * 100, topic: modelMetrics.topic_classifier.accuracy * 100 },
    { metric: 'Precision', sentiment: modelMetrics.sentiment_classifier.precision * 100, spam: modelMetrics.spam_detector.precision * 100, topic: modelMetrics.topic_classifier.precision * 100 },
    { metric: 'Recall', sentiment: modelMetrics.sentiment_classifier.recall * 100, spam: modelMetrics.spam_detector.recall * 100, topic: modelMetrics.topic_classifier.recall * 100 },
    { metric: 'F1 Score', sentiment: modelMetrics.sentiment_classifier.f1_score * 100, spam: modelMetrics.spam_detector.f1_score * 100, topic: modelMetrics.topic_classifier.f1_score * 100 },
  ]

  return (
    <div className="space-y-6">
      {/* Model Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {models.map((model) => (
          <ModelCard key={model.key} model={model} />
        ))}
      </div>

      {/* Radar Chart — Model Comparison */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <h3 className="text-sm font-semibold text-gray-700 mb-1">
          Model Performance Comparison
        </h3>
        <p className="text-xs text-gray-400 mb-4">
          Accuracy, Precision, Recall, F1 — the four key ML evaluation metrics
        </p>
        <ResponsiveContainer width="100%" height={300}>
          <RadarChart data={radarData}>
            <PolarGrid />
            <PolarAngleAxis dataKey="metric" tick={{ fontSize: 12 }} />
            <PolarRadiusAxis angle={30} domain={[0, 100]} tick={{ fontSize: 10 }} />
            <Radar name="Sentiment" dataKey="sentiment" stroke="#8b5cf6" fill="#8b5cf6" fillOpacity={0.2} />
            <Radar name="Spam" dataKey="spam" stroke="#ef4444" fill="#ef4444" fillOpacity={0.2} />
            <Radar name="Topic" dataKey="topic" stroke="#3b82f6" fill="#3b82f6" fillOpacity={0.2} />
            <Tooltip />
          </RadarChart>
        </ResponsiveContainer>
        <div className="flex justify-center gap-6 mt-2">
          <Legend color="#8b5cf6" label="Sentiment Classifier" />
          <Legend color="#ef4444" label="Spam Detector" />
          <Legend color="#3b82f6" label="Topic Classifier" />
        </div>
      </div>

      {/* Metrics Explanation */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <h3 className="text-sm font-semibold text-gray-700 mb-4">
          📚 What These Metrics Mean (AIF-C01 Exam Concepts)
        </h3>
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <MetricExplanation
            name="Accuracy"
            formula="(TP + TN) / Total"
            explanation="Of ALL predictions, what percentage were correct? Simple but can be misleading with imbalanced data."
            example="94% of reviews were classified into the correct sentiment category."
          />
          <MetricExplanation
            name="Precision"
            formula="TP / (TP + FP)"
            explanation="When the model says 'spam', how often is it actually spam? High precision = few false alarms."
            example="95% of reviews flagged as spam were actually spam (5% were legitimate reviews incorrectly flagged)."
          />
          <MetricExplanation
            name="Recall"
            formula="TP / (TP + FN)"
            explanation="Of all actual spam reviews, how many did we catch? High recall = few missed cases."
            example="89% of actual spam was caught (11% of spam slipped through undetected)."
          />
          <MetricExplanation
            name="F1 Score"
            formula="2 × (P × R) / (P + R)"
            explanation="Harmonic mean of precision and recall. Balances both — useful when you need both to be good."
            example="F1 of 0.92 means the spam detector has a good balance of catching spam without flagging legitimate reviews."
          />
        </div>
      </div>

      {/* MLOps Status */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <h3 className="text-sm font-semibold text-gray-700 mb-4">
          🔄 MLOps Pipeline Status
        </h3>
        <div className="space-y-3">
          <PipelineStage name="Data Ingestion" status="running" detail="847 reviews processed today" />
          <PipelineStage name="Data Preparation" status="completed" detail="Last run: 2 hours ago" />
          <PipelineStage name="Model Training" status="completed" detail="Last retrained: Nov 5, 2024" />
          <PipelineStage name="Model Evaluation" status="completed" detail="All models above F1 threshold (0.85)" />
          <PipelineStage name="Model Deployment" status="running" detail="3 endpoints active (SageMaker)" />
          <PipelineStage name="Model Monitoring" status="running" detail="No drift detected" />
        </div>

        <div className="mt-4 p-3 bg-green-50 rounded-lg border border-green-200">
          <p className="text-xs text-green-700">
            ✅ All models performing above retraining threshold (F1 ≥ 0.85). Next scheduled retrain: Dec 1, 2024.
          </p>
        </div>
      </div>
    </div>
  )
}

function ModelCard({ model }) {
  const f1Color = model.f1_score >= 0.9 ? 'text-green-600' : model.f1_score >= 0.85 ? 'text-amber-600' : 'text-red-600'

  return (
    <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-5">
      <h4 className="text-sm font-semibold text-gray-800">{model.name}</h4>
      <p className="text-xs text-gray-400 mt-0.5">Last trained: {model.last_trained}</p>

      <div className="mt-4 space-y-2">
        <MetricBar label="Accuracy" value={model.accuracy} />
        <MetricBar label="Precision" value={model.precision} />
        <MetricBar label="Recall" value={model.recall} />
        <div className="flex items-center justify-between pt-2 border-t border-gray-100">
          <span className="text-xs font-medium text-gray-600">F1 Score</span>
          <span className={`text-lg font-bold ${f1Color}`}>
            {(model.f1_score * 100).toFixed(1)}%
          </span>
        </div>
      </div>
    </div>
  )
}

function MetricBar({ label, value }) {
  const percentage = Math.round(value * 100)
  const barColor = percentage >= 90 ? 'bg-green-500' : percentage >= 85 ? 'bg-amber-500' : 'bg-red-500'

  return (
    <div>
      <div className="flex justify-between text-xs mb-0.5">
        <span className="text-gray-500">{label}</span>
        <span className="font-medium text-gray-700">{percentage}%</span>
      </div>
      <div className="w-full h-1.5 bg-gray-100 rounded-full overflow-hidden">
        <div className={`h-full rounded-full ${barColor}`} style={{ width: `${percentage}%` }} />
      </div>
    </div>
  )
}

function MetricExplanation({ name, formula, explanation, example }) {
  return (
    <div className="p-4 bg-gray-50 rounded-lg border border-gray-100">
      <div className="flex items-center justify-between mb-1">
        <h5 className="text-sm font-semibold text-gray-800">{name}</h5>
        <code className="text-xs bg-gray-200 px-2 py-0.5 rounded text-gray-600">{formula}</code>
      </div>
      <p className="text-xs text-gray-600 mb-2">{explanation}</p>
      <p className="text-xs text-indigo-600 italic">Example: {example}</p>
    </div>
  )
}

function PipelineStage({ name, status, detail }) {
  const statusStyles = {
    running: { dot: 'bg-green-500 animate-pulse', text: 'text-green-700', bg: 'bg-green-50' },
    completed: { dot: 'bg-blue-500', text: 'text-blue-700', bg: 'bg-blue-50' },
    failed: { dot: 'bg-red-500', text: 'text-red-700', bg: 'bg-red-50' },
    pending: { dot: 'bg-gray-400', text: 'text-gray-600', bg: 'bg-gray-50' },
  }

  const style = statusStyles[status] || statusStyles.pending

  return (
    <div className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
      <div className="flex items-center gap-3">
        <div className={`w-2.5 h-2.5 rounded-full ${style.dot}`} />
        <span className="text-sm font-medium text-gray-700">{name}</span>
      </div>
      <span className="text-xs text-gray-500">{detail}</span>
    </div>
  )
}

function Legend({ color, label }) {
  return (
    <div className="flex items-center gap-1.5">
      <div className="w-3 h-3 rounded-sm" style={{ backgroundColor: color }} />
      <span className="text-xs text-gray-600">{label}</span>
    </div>
  )
}

export default MLMetrics
