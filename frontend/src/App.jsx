import React, { useState } from 'react'
import Dashboard from './components/Dashboard'
import ReviewFeed from './components/ReviewFeed'
import MLMetrics from './components/MLMetrics'
import AISummary from './components/AISummary'
import GenAILab from './components/GenAILab'
import ResponsibleAI from './components/ResponsibleAI'

function App() {
  const [activeTab, setActiveTab] = useState('dashboard')

  const tabs = [
    { id: 'dashboard', label: '📊 Dashboard', domain: '1' },
    { id: 'reviews', label: '💬 Reviews', domain: '1' },
    { id: 'ai-summary', label: '🤖 AI Summary', domain: '1-2' },
    { id: 'ml-metrics', label: '📈 ML Metrics', domain: '1' },
    { id: 'genai-lab', label: '🧪 GenAI Lab', domain: '2-3' },
    { id: 'responsible-ai', label: '🔒 Responsible AI', domain: '4-5' },
  ]

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            <div className="flex items-center gap-3">
              <div className="w-8 h-8 bg-indigo-600 rounded-lg flex items-center justify-center">
                <span className="text-white text-sm font-bold">RI</span>
              </div>
              <h1 className="text-xl font-semibold text-gray-900">
                AI Review Intelligence Platform
              </h1>
            </div>
            <div className="flex items-center gap-4">
              <span className="text-sm text-gray-500">
                Powered by AWS AI/ML Services
              </span>
              <div className="w-2 h-2 bg-green-500 rounded-full animate-pulse" />
              <span className="text-xs text-green-600 font-medium">Live</span>
            </div>
          </div>
        </div>
      </header>

      {/* Navigation Tabs */}
      <nav className="bg-white border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex gap-1">
            {tabs.map((tab) => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${
                  activeTab === tab.id
                    ? 'border-indigo-600 text-indigo-600'
                    : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300'
                }`}
              >
                {tab.label}
                <span className="ml-1.5 text-xs text-gray-400">D{tab.domain}</span>
              </button>
            ))}
          </div>
        </div>
      </nav>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {activeTab === 'dashboard' && <Dashboard />}
        {activeTab === 'reviews' && <ReviewFeed />}
        {activeTab === 'ai-summary' && <AISummary />}
        {activeTab === 'ml-metrics' && <MLMetrics />}
        {activeTab === 'genai-lab' && <GenAILab />}
        {activeTab === 'responsible-ai' && <ResponsibleAI />}
      </main>

      {/* Footer */}
      <footer className="bg-white border-t border-gray-200 mt-12">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <p className="text-center text-sm text-gray-400">
            AI Customer Review Intelligence Platform — Built with Go, React, and AWS AI/ML Services
            (Comprehend, Bedrock, SageMaker, Translate, Transcribe)
          </p>
        </div>
      </footer>
    </div>
  )
}

export default App
