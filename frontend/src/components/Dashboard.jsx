import React from 'react'
import {
  PieChart, Pie, Cell, BarChart, Bar, XAxis, YAxis, CartesianGrid,
  Tooltip, ResponsiveContainer, AreaChart, Area, Legend
} from 'recharts'
import { sentimentSummary, topicClusters, sentimentTrend, businessMetrics } from '../data/mockData'

const SENTIMENT_COLORS = {
  positive: '#10b981',
  negative: '#ef4444',
  neutral: '#6b7280',
  mixed: '#f59e0b',
}

function Dashboard() {
  const pieData = [
    { name: 'Positive', value: sentimentSummary.positive, color: SENTIMENT_COLORS.positive },
    { name: 'Negative', value: sentimentSummary.negative, color: SENTIMENT_COLORS.negative },
    { name: 'Mixed', value: sentimentSummary.mixed, color: SENTIMENT_COLORS.mixed },
  ]

  const avgRating = 3.2
  const totalReviews = sentimentSummary.total

  return (
    <div className="space-y-6">
      {/* KPI Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <KPICard
          title="Reviews Today"
          value={businessMetrics.reviews_processed_today}
          subtitle="Processed by AI pipeline"
          icon="📥"
        />
        <KPICard
          title="Avg Sentiment"
          value={`${Math.round((sentimentSummary.positive / totalReviews) * 100)}% Positive`}
          subtitle={`${totalReviews} reviews analyzed`}
          icon="😊"
        />
        <KPICard
          title="Spam Caught"
          value={businessMetrics.spam_caught}
          subtitle="Flagged by fraud detection"
          icon="🛡️"
        />
        <KPICard
          title="Avg Response Time"
          value={`${businessMetrics.avg_response_time_ms}ms`}
          subtitle="Real-time inference latency"
          icon="⚡"
        />
      </div>

      {/* Charts Row */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Sentiment Distribution (Pie) */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h3 className="text-sm font-semibold text-gray-700 mb-4">
            Sentiment Distribution
          </h3>
          <p className="text-xs text-gray-400 mb-2">Amazon Comprehend (NLP)</p>
          <ResponsiveContainer width="100%" height={200}>
            <PieChart>
              <Pie
                data={pieData}
                cx="50%"
                cy="50%"
                innerRadius={50}
                outerRadius={80}
                dataKey="value"
                label={({ name, value }) => `${name}: ${value}`}
              >
                {pieData.map((entry, index) => (
                  <Cell key={index} fill={entry.color} />
                ))}
              </Pie>
              <Tooltip />
            </PieChart>
          </ResponsiveContainer>
        </div>

        {/* Topic Clusters (Bar) */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h3 className="text-sm font-semibold text-gray-700 mb-4">
            Topic Clusters (AI Discovered)
          </h3>
          <p className="text-xs text-gray-400 mb-2">Unsupervised Learning — K-Means</p>
          <ResponsiveContainer width="100%" height={200}>
            <BarChart data={topicClusters} layout="vertical">
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis type="number" />
              <YAxis type="category" dataKey="label" width={100} tick={{ fontSize: 11 }} />
              <Tooltip />
              <Bar dataKey="count" radius={[0, 4, 4, 0]}>
                {topicClusters.map((entry, index) => (
                  <Cell key={index} fill={entry.color} />
                ))}
              </Bar>
            </BarChart>
          </ResponsiveContainer>
        </div>

        {/* Sentiment Trend (Area) */}
        <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
          <h3 className="text-sm font-semibold text-gray-700 mb-4">
            Sentiment Trend (Time-Series)
          </h3>
          <p className="text-xs text-gray-400 mb-2">Forecasting — DeepAR+</p>
          <ResponsiveContainer width="100%" height={200}>
            <AreaChart data={sentimentTrend}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="date" tick={{ fontSize: 10 }} />
              <YAxis tick={{ fontSize: 10 }} />
              <Tooltip />
              <Area type="monotone" dataKey="positive" stackId="1" stroke="#10b981" fill="#10b981" fillOpacity={0.6} />
              <Area type="monotone" dataKey="mixed" stackId="1" stroke="#f59e0b" fill="#f59e0b" fillOpacity={0.6} />
              <Area type="monotone" dataKey="negative" stackId="1" stroke="#ef4444" fill="#ef4444" fillOpacity={0.6} />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </div>

      {/* Business Metrics */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-6">
        <h3 className="text-sm font-semibold text-gray-700 mb-4">
          Business Impact Metrics
        </h3>
        <div className="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
          <MetricBadge label="Cost/Review" value={`$${businessMetrics.cost_per_review}`} />
          <MetricBadge label="Auto Responses" value={businessMetrics.auto_responses_sent} />
          <MetricBadge label="Human Escalations" value={businessMetrics.human_escalations} />
          <MetricBadge label="Spam Blocked" value={businessMetrics.spam_caught} />
          <MetricBadge label="Inference Latency" value={`${businessMetrics.avg_response_time_ms}ms`} />
          <MetricBadge label="Automation Rate" value="93%" />
        </div>
      </div>

      {/* Architecture Note */}
      <div className="bg-indigo-50 border border-indigo-200 rounded-xl p-4">
        <p className="text-sm text-indigo-700">
          <strong>How this works:</strong> Reviews are ingested via the Go API → stored in DynamoDB/S3 →
          analyzed by Amazon Comprehend (sentiment), Bedrock (summaries), and SageMaker (classification/clustering) →
          results displayed here in real-time. The ML pipeline retrains models when F1 score drops below 0.85.
        </p>
      </div>
    </div>
  )
}

function KPICard({ title, value, subtitle, icon }) {
  return (
    <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-5">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm text-gray-500">{title}</p>
          <p className="text-2xl font-bold text-gray-900 mt-1">{value}</p>
          <p className="text-xs text-gray-400 mt-1">{subtitle}</p>
        </div>
        <span className="text-3xl">{icon}</span>
      </div>
    </div>
  )
}

function MetricBadge({ label, value }) {
  return (
    <div className="text-center p-3 bg-gray-50 rounded-lg">
      <p className="text-lg font-semibold text-gray-900">{value}</p>
      <p className="text-xs text-gray-500 mt-1">{label}</p>
    </div>
  )
}

export default Dashboard
