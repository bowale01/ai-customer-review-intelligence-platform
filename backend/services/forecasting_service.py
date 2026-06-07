"""
Forecasting Service — Time-Series ML

Demonstrates:
- Time-series data: Data points indexed by time (review volume, sentiment trends)
- Supervised learning: Predicting future values from historical patterns
- Batch inferencing: Forecasts generated periodically, not on every request
- Business metrics: Forecasting helps with capacity planning and ROI

AI Concepts Covered:
- Task 1.1: Time-series data type, supervised learning, batch inferencing
- Task 1.2: Forecasting use case (demand prediction, trend analysis)
- Task 1.3: SageMaker built-in algorithms (DeepAR+), model deployment
"""

from datetime import datetime, timedelta
from typing import Optional

import numpy as np
from models.schemas import ForecastResult


class ForecastingService:
    """
    Predicts future review trends using time-series ML models.

    Time-series forecasting is a form of SUPERVISED LEARNING where:
    - Input: Historical data points ordered by time
    - Output: Predicted future values

    Use cases in this platform:
    - Predict review volume (capacity planning)
    - Forecast sentiment trends (early warning for product issues)
    - Seasonal pattern detection (holiday spikes)

    In production, this would use Amazon Forecast or SageMaker's DeepAR+
    algorithm, which is a deep learning model designed for time-series.
    """

    def __init__(self):
        # In production: boto3 client for Amazon Forecast or SageMaker
        pass

    def forecast_review_volume(
        self,
        historical_data: list[dict],
        forecast_days: int = 30,
    ) -> ForecastResult:
        """
        Predict future daily review volume.

        Uses historical review counts to predict future volume.
        This helps with:
        - Infrastructure capacity planning
        - Staffing for manual review teams
        - Budget forecasting for AI processing costs

        Time-series data format:
        [{"date": "2024-01-01", "value": 150}, {"date": "2024-01-02", "value": 163}, ...]
        """
        # Extract values from historical data
        values = [point["value"] for point in historical_data]

        # Simple forecasting using moving average + trend
        # In production: Amazon Forecast DeepAR+ or Prophet
        predictions = self._simple_forecast(values, forecast_days)

        # Generate prediction dates
        last_date = datetime.strptime(historical_data[-1]["date"], "%Y-%m-%d")
        prediction_dates = [
            (last_date + timedelta(days=i + 1)).strftime("%Y-%m-%d")
            for i in range(forecast_days)
        ]

        # Calculate confidence intervals
        std_dev = np.std(values[-30:]) if len(values) >= 30 else np.std(values)

        forecast_points = []
        for i, (date, value) in enumerate(zip(prediction_dates, predictions)):
            # Uncertainty grows with forecast horizon
            uncertainty = std_dev * (1 + i * 0.1)
            forecast_points.append({
                "date": date,
                "value": round(value, 1),
                "lower_bound": round(value - 1.96 * uncertainty, 1),
                "upper_bound": round(value + 1.96 * uncertainty, 1),
            })

        return ForecastResult(
            metric="daily_review_volume",
            predictions=forecast_points,
            confidence_interval=0.95,
            model_used="MovingAverage+Trend (demo) / DeepAR+ (production)",
        )

    def forecast_sentiment_trend(
        self,
        historical_sentiment: list[dict],
        forecast_days: int = 14,
    ) -> ForecastResult:
        """
        Predict future average sentiment scores.

        Early warning system: If sentiment is predicted to decline,
        product teams can investigate proactively.

        This demonstrates how AI assists human decision-making —
        the forecast doesn't make the decision, it alerts humans
        to potential issues.
        """
        values = [point["value"] for point in historical_sentiment]
        predictions = self._simple_forecast(values, forecast_days)

        last_date = datetime.strptime(historical_sentiment[-1]["date"], "%Y-%m-%d")
        prediction_dates = [
            (last_date + timedelta(days=i + 1)).strftime("%Y-%m-%d")
            for i in range(forecast_days)
        ]

        std_dev = np.std(values[-14:]) if len(values) >= 14 else np.std(values)

        forecast_points = []
        for i, (date, value) in enumerate(zip(prediction_dates, predictions)):
            uncertainty = std_dev * (1 + i * 0.05)
            # Sentiment bounded between -1 and 1
            forecast_points.append({
                "date": date,
                "value": round(max(-1, min(1, value)), 3),
                "lower_bound": round(max(-1, value - 1.96 * uncertainty), 3),
                "upper_bound": round(min(1, value + 1.96 * uncertainty), 3),
            })

        return ForecastResult(
            metric="average_sentiment_score",
            predictions=forecast_points,
            confidence_interval=0.95,
            model_used="ExponentialSmoothing (demo) / DeepAR+ (production)",
        )

    def detect_seasonal_patterns(self, historical_data: list[dict]) -> dict:
        """
        Identify recurring patterns in review data.

        Seasonal decomposition separates time-series into:
        - Trend: Long-term direction (growing/declining)
        - Seasonality: Recurring patterns (weekly, monthly, yearly)
        - Residual: Random noise

        This helps understand WHEN reviews spike and WHY.
        """
        values = np.array([point["value"] for point in historical_data])

        if len(values) < 14:
            return {"error": "Need at least 14 data points for pattern detection"}

        # Simple weekly pattern detection
        weekly_avg = []
        for day in range(7):
            day_values = values[day::7]
            weekly_avg.append(float(np.mean(day_values)))

        # Trend detection (simple linear regression)
        x = np.arange(len(values))
        slope = np.polyfit(x, values, 1)[0]

        return {
            "trend_direction": "increasing" if slope > 0 else "decreasing",
            "trend_strength": abs(float(slope)),
            "weekly_pattern": {
                "monday": weekly_avg[0] if len(weekly_avg) > 0 else 0,
                "tuesday": weekly_avg[1] if len(weekly_avg) > 1 else 0,
                "wednesday": weekly_avg[2] if len(weekly_avg) > 2 else 0,
                "thursday": weekly_avg[3] if len(weekly_avg) > 3 else 0,
                "friday": weekly_avg[4] if len(weekly_avg) > 4 else 0,
                "saturday": weekly_avg[5] if len(weekly_avg) > 5 else 0,
                "sunday": weekly_avg[6] if len(weekly_avg) > 6 else 0,
            },
            "peak_day": ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"][
                int(np.argmax(weekly_avg))
            ],
        }

    def _simple_forecast(self, values: list[float], horizon: int) -> list[float]:
        """
        Simple forecasting for demonstration.

        In production, this would be replaced by:
        - Amazon Forecast (managed service)
        - SageMaker DeepAR+ (deep learning for time-series)
        - Prophet (open-source, good for seasonal data)
        """
        if len(values) < 7:
            # Not enough data — return mean
            mean_val = np.mean(values)
            return [float(mean_val)] * horizon

        # Exponential moving average + trend
        window = min(7, len(values))
        weights = np.exp(np.linspace(-1, 0, window))
        weights /= weights.sum()

        recent = values[-window:]
        ema = np.average(recent, weights=weights)

        # Calculate trend from last 7 days
        if len(values) >= 14:
            trend = (np.mean(values[-7:]) - np.mean(values[-14:-7])) / 7
        else:
            trend = 0

        predictions = []
        for i in range(horizon):
            pred = ema + trend * (i + 1)
            # Add slight randomness for realism
            pred += np.random.normal(0, np.std(values[-window:]) * 0.1)
            predictions.append(max(0, float(pred)))

        return predictions
