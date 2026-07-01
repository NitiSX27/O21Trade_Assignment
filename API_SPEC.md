# API Spec

Base URL: `http://localhost:8080`

## Health Check

`GET /health`

```json
{
  "success": true,
  "message": "Server is running"
}
```

## Create Reward

`POST /reward`

Request:

```json
{
  "userId": "550e8400-e29b-41d4-a716-446655440000",
  "stock": "RELIANCE",
  "quantity": "1.5",
  "rewardedAt": "2026-07-02T12:00:00Z"
}
```

Response:

```json
{
  "success": true,
  "message": "Reward Added Successfully"
}
```

## Get Today Stocks

`GET /today-stocks/{userId}`

```json
{
  "success": true,
  "count": 1,
  "data": [
    {
      "id": "reward-uuid",
      "userId": "550e8400-e29b-41d4-a716-446655440000",
      "stock": "RELIANCE",
      "quantity": "1.500000",
      "rewardedAt": "2026-07-02T12:00:00Z"
    }
  ]
}
```

## Get Historical INR

`GET /historical-inr/{userId}`

```json
{
  "success": true,
  "data": {
    "date": "2026-07-01",
    "totalInrValue": "31978.1394"
  }
}
```

## Get Stats

`GET /stats/{userId}`

```json
{
  "success": true,
  "data": {
    "totalSharesToday": {
      "RELIANCE": "1.500000"
    },
    "portfolioValue": "36176.5534"
  }
}
```

## Get Portfolio

`GET /portfolio/{userId}`

```json
{
  "success": true,
  "count": 2,
  "data": [
    {
      "symbol": "RELIANCE",
      "quantity": "10.000000",
      "inrValue": "27990.6440"
    },
    {
      "symbol": "TCS",
      "quantity": "2.000000",
      "inrValue": "8199.9594"
    }
  ]
}
```

INR values can change between calls because prices are mocked with a small random change.
