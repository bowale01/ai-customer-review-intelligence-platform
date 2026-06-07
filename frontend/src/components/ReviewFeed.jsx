import React, { useState } from 'react'
import { reviews } from '../data/mockData'

const SENTIMENT_STYLES = {
  positive: { bg: 'bg-green-50', text: 'text-green-700', border: 'border-green-200', icon: '😊' },
  negative: { bg: 'bg-red-50', text: 'text-red-700', border: 'border-red-200', icon: '😠' },
  neutral: { bg: 'bg-gray-50', text: 'text-gray-700', border: 'border-gray-200', icon: '😐' },
  mixed: { bg: 'bg-amber-50', text: 'text-amber-700', border: 'border-amber-200', icon: '🤔' },
}

function ReviewFeed() {
  const [filter, setFilter] = useState('all')
  const [showSpam, setShowSpam] = useState(false)

  const filteredReviews = reviews.filter((review) => {
    if (!showSpam && review.spam_score > 0.7) return false
    if (filter === 'all') return true
    return review.sentiment.label === filter
  })

  const spamCount = reviews.filter((r) => r.spam_score > 0.7).length

  return (
    <div className="space-y-6">
      {/* Filters */}
      <div className="bg-white rounded-xl shadow-sm border border-gray-200 p-4">
        <div className="flex flex-wrap items-center gap-3">
          <span className="text-sm font-medium text-gray-600">Filter by sentiment:</span>
          {['all', 'positive', 'negative', 'mixed'].map((f) => (
            <button
              key={f}
              onClick={() => setFilter(f)}
              className={`px-3 py-1.5 text-sm rounded-full border transition-colors ${
                filter === f
                  ? 'bg-indigo-600 text-white border-indigo-600'
                  : 'bg-white text-gray-600 border-gray-300 hover:border-indigo-300'
              }`}
            >
              {f === 'all' ? 'All' : f.charAt(0).toUpperCase() + f.slice(1)}
            </button>
          ))}

          <div className="ml-auto flex items-center gap-2">
            <label className="flex items-center gap-2 text-sm text-gray-600 cursor-pointer">
              <input
                type="checkbox"
                checked={showSpam}
                onChange={(e) => setShowSpam(e.target.checked)}
                className="rounded border-gray-300"
              />
              Show spam ({spamCount} flagged)
            </label>
          </div>
        </div>
      </div>

      {/* Review List */}
      <div className="space-y-4">
        {filteredReviews.map((review) => (
          <ReviewCard key={review.id} review={review} />
        ))}
      </div>

      {filteredReviews.length === 0 && (
        <div className="text-center py-12 text-gray-400">
          No reviews match the current filter.
        </div>
      )}
    </div>
  )
}

function ReviewCard({ review }) {
  const [expanded, setExpanded] = useState(false)
  const style = SENTIMENT_STYLES[review.sentiment.label]
  const isSpam = review.spam_score > 0.7

  return (
    <div className={`bg-white rounded-xl shadow-sm border ${isSpam ? 'border-red-300 bg-red-50/30' : 'border-gray-200'} p-5`}>
      {/* Header */}
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 bg-gray-100 rounded-full flex items-center justify-center text-sm font-medium text-gray-600">
            {review.user.charAt(0).toUpperCase()}
          </div>
          <div>
            <p className="text-sm font-medium text-gray-900">{review.user}</p>
            <p className="text-xs text-gray-400">{review.date}</p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          {/* Star Rating */}
          <div className="flex items-center gap-0.5">
            {[1, 2, 3, 4, 5].map((star) => (
              <span key={star} className={`text-sm ${star <= review.rating ? 'text-yellow-400' : 'text-gray-200'}`}>
                ★
              </span>
            ))}
          </div>

          {/* Sentiment Badge */}
          <span className={`px-2 py-0.5 text-xs font-medium rounded-full border ${style.bg} ${style.text} ${style.border}`}>
            {style.icon} {review.sentiment.label}
          </span>

          {/* Spam Badge */}
          {isSpam && (
            <span className="px-2 py-0.5 text-xs font-medium rounded-full bg-red-100 text-red-700 border border-red-200">
              🚨 Spam {Math.round(review.spam_score * 100)}%
            </span>
          )}
        </div>
      </div>

      {/* Title & Body */}
      <h4 className="text-sm font-semibold text-gray-800 mt-3">{review.title}</h4>
      <p className="text-sm text-gray-600 mt-1 leading-relaxed">{review.body}</p>

      {/* AI Analysis (expandable) */}
      <button
        onClick={() => setExpanded(!expanded)}
        className="mt-3 text-xs text-indigo-600 hover:text-indigo-800 font-medium"
      >
        {expanded ? '▼ Hide AI Analysis' : '▶ Show AI Analysis'}
      </button>

      {expanded && (
        <div className="mt-3 p-3 bg-gray-50 rounded-lg border border-gray-100 space-y-2">
          <div className="grid grid-cols-2 gap-3 text-xs">
            <div>
              <span className="text-gray-500">Category:</span>{' '}
              <span className="font-medium text-gray-700">{review.category.replace('_', ' ')}</span>
            </div>
            <div>
              <span className="text-gray-500">Confidence:</span>{' '}
              <span className="font-medium text-gray-700">{Math.round(review.sentiment.confidence * 100)}%</span>
            </div>
            <div>
              <span className="text-gray-500">Spam Score:</span>{' '}
              <span className={`font-medium ${review.spam_score > 0.5 ? 'text-red-600' : 'text-green-600'}`}>
                {Math.round(review.spam_score * 100)}%
              </span>
            </div>
            <div>
              <span className="text-gray-500">Inference:</span>{' '}
              <span className="font-medium text-gray-700">Real-time (230ms)</span>
            </div>
          </div>

          {review.key_phrases.length > 0 && (
            <div className="pt-2 border-t border-gray-200">
              <span className="text-xs text-gray-500">Key Phrases (NLP): </span>
              <div className="flex flex-wrap gap-1 mt-1">
                {review.key_phrases.map((phrase, i) => (
                  <span key={i} className="px-2 py-0.5 text-xs bg-indigo-50 text-indigo-700 rounded-full">
                    {phrase}
                  </span>
                ))}
              </div>
            </div>
          )}

          {/* Sentiment Score Breakdown */}
          <div className="pt-2 border-t border-gray-200">
            <span className="text-xs text-gray-500">Sentiment Scores:</span>
            <div className="flex gap-3 mt-1">
              {Object.entries(review.sentiment.scores).map(([key, value]) => (
                <div key={key} className="text-xs">
                  <span className="text-gray-400">{key}:</span>{' '}
                  <span className="font-mono">{(value * 100).toFixed(0)}%</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export default ReviewFeed
