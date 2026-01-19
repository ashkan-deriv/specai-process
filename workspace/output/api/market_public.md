# Market Service Public API Specification

**Version**: 1.0  
**Date**: 2026-01-19  
**Status**: Draft  
**Service**: Market (SVC-MK-Q2M)  
**API Type**: Public  

---

## Overview

The Market Public API provides access to tradeable instrument reference data for the Swipe Game platform. This API serves the frontend application's need to display available volatility indices and their parameters. The API is read-only as instruments are system-defined reference data.

### Target Consumers
- Flutter mobile application (primary)
- Web application
- Future third-party integrations

### Scope
- List all available volatility instruments
- Retrieve individual instrument details with GBM parameters
- No CRUD operations (instruments are reference data)

---

## Authentication & Authorization

### V1 Authentication
For V1, the Market API is publicly accessible without authentication as it only provides reference data. This decision aligns with the PRD's security approach where full authentication is deferred to Phase 2.

**Note**: Future versions may implement JWT authentication for rate limiting and usage tracking purposes.

### Rate Limiting
| Tier | Requests/min | Burst |
|------|--------------|-------|
| Default | 100 | 20 |

---

## Base Configuration

| Setting | Value |
|---------|-------|
| Base URL | `https://api.swipegame.io` |
| Protocol | REST (HTTP/HTTPS) |
| Content-Type | `application/json` |
| Character Encoding | UTF-8 |
| API Version | v1 |
| Versioning Strategy | URL path versioning |

---

## Table of Endpoints

| Method | Path | Summary | Endpoint ID |
|--------|------|---------|-------------|
| GET | `/v1/instruments` | List all instruments | API-MK-L4R |
| GET | `/v1/instruments/{symbol}` | Get instrument details | API-MK-D7K |

---

## Endpoints & Methods

### API-MK-L4R: List All Instruments

**GET** `/v1/instruments`

Lists all available volatility instruments for trading. Returns the four predefined volatility series with their parameters.

#### Purpose
Provides the frontend settings dropdown with available market options. Enables traders to see which volatility indices are available for trading.

#### User Stories Covered
- US-UI-T28B: View available instruments
- US-UI-T29C: Select from Vol50/100/200/300

#### Query Parameters
| Parameter | Type | Required | Default | Description |
|-----------|------|----------|---------|-------------|
| `active_only` | boolean | No | false | If true, returns only active instruments |

#### Request
```http
GET /v1/instruments HTTP/1.1
Host: api.swipegame.io
Accept: application/json
```

#### Response

**200 OK**
```json
{
  "instruments": [
    {
      "symbol": "Vol50",
      "name": "Volatility 50 Index",
      "description": "Low volatility synthetic index with 50% annual volatility",
      "volatility": "0.50",
      "initial_value": "10000",
      "interest_rate": "0",
      "quanto_drift": "0",
      "precision": "0.001",
      "is_active": true,
      "is_default": false
    },
    {
      "symbol": "Vol100",
      "name": "Volatility 100 Index",
      "description": "Standard volatility synthetic index with 100% annual volatility",
      "volatility": "1.00",
      "initial_value": "50000",
      "interest_rate": "0",
      "quanto_drift": "0",
      "precision": "0.001",
      "is_active": true,
      "is_default": true
    },
    {
      "symbol": "Vol200",
      "name": "Volatility 200 Index",
      "description": "High volatility synthetic index with 200% annual volatility",
      "volatility": "2.00",
      "initial_value": "100000",
      "interest_rate": "0",
      "quanto_drift": "0",
      "precision": "0.001",
      "is_active": true,
      "is_default": false
    },
    {
      "symbol": "Vol300",
      "name": "Volatility 300 Index",
      "description": "Extreme volatility synthetic index with 300% annual volatility",
      "volatility": "3.00",
      "initial_value": "200000",
      "interest_rate": "0",
      "quanto_drift": "0",
      "precision": "0.001",
      "is_active": true,
      "is_default": false
    }
  ],
  "count": 4
}
```

#### Error Responses

**500 Internal Server Error**
```json
{
  "error": {
    "code": "ERR-MK-S5X",
    "message": "Internal server error",
    "details": "Unable to retrieve instruments"
  }
}
```

---

### API-MK-D7K: Get Instrument Details

**GET** `/v1/instruments/{symbol}`

Retrieves detailed information for a specific volatility instrument by its symbol.

#### Purpose
Provides complete instrument details including all GBM parameters needed for price series generation. Used when the frontend needs to display or validate instrument-specific information.

#### User Stories Covered
- FEA-MK-Q2M: Instrument listing with full details

#### Path Parameters
| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `symbol` | string | Yes | Instrument symbol (e.g., "Vol50", "Vol100", "Vol200", "Vol300") |

#### Request
```http
GET /v1/instruments/Vol100 HTTP/1.1
Host: api.swipegame.io
Accept: application/json
```

#### Response

**200 OK**
```json
{
  "symbol": "Vol100",
  "name": "Volatility 100 Index",
  "description": "Standard volatility synthetic index with 100% annual volatility",
  "volatility": "1.00",
  "initial_value": "50000",
  "interest_rate": "0",
  "quanto_drift": "0",
  "precision": "0.001",
  "is_active": true,
  "is_default": true
}
```

#### Error Responses

**404 Not Found**
```json
{
  "error": {
    "code": "ERR-MK-N4F",
    "message": "Instrument not found",
    "details": "No instrument exists with symbol 'InvalidSymbol'"
  }
}
```

**500 Internal Server Error**
```json
{
  "error": {
    "code": "ERR-MK-S5X",
    "message": "Internal server error",
    "details": "Unable to retrieve instrument"
  }
}
```

---

## Data Models & Schemas

### Instrument

Represents a tradeable volatility instrument with GBM parameters.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `symbol` | string | Yes | Unique instrument identifier (e.g., "Vol50", "Vol100") |
| `name` | string | Yes | Human-readable instrument name |
| `description` | string | Yes | Detailed description of the instrument |
| `volatility` | string | Yes | Annual volatility factor as decimal string (e.g., "0.50" = 50%) |
| `initial_value` | string | Yes | Starting price value for GBM generation |
| `interest_rate` | string | Yes | Interest rate parameter for GBM (always "0") |
| `quanto_drift` | string | Yes | Quanto drift parameter for GBM (always "0") |
| `precision` | string | Yes | Price precision for rounding (e.g., "0.001") |
| `is_active` | boolean | Yes | Whether instrument is available for trading |
| `is_default` | boolean | Yes | Whether this is the default instrument (Vol100) |

### InstrumentList

Response wrapper for listing multiple instruments.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `instruments` | Instrument[] | Yes | Array of instrument objects |
| `count` | integer | Yes | Total number of instruments returned |

### Error

Standard error response format.

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `error` | ErrorDetail | Yes | Error details object |

### ErrorDetail

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `code` | string | Yes | Unique error code (e.g., "ERR-MK-N4F") |
| `message` | string | Yes | Human-readable error message |
| `details` | string | No | Additional error context |

---

## Error Handling

### Standard Error Format

All error responses follow this consistent format:

```json
{
  "error": {
    "code": "ERR-MK-XXX",
    "message": "Human-readable message",
    "details": "Optional additional context"
  }
}
```

### Error Codes

| Code | HTTP Status | Description | When Returned |
|------|-------------|-------------|---------------|
| ERR-MK-N4F | 404 | Instrument not found | Symbol doesn't exist |
| ERR-MK-B4R | 400 | Invalid request | Malformed request parameters |
| ERR-MK-R4L | 429 | Rate limit exceeded | Too many requests |
| ERR-MK-S5X | 500 | Internal server error | Unexpected server failure |

### HTTP Status Code Usage

| Status | Meaning | Usage |
|--------|---------|-------|
| 200 | OK | Successful retrieval |
| 400 | Bad Request | Invalid query parameters |
| 404 | Not Found | Instrument symbol not found |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Server-side failure |

---

## Integration Guide

### Getting Started

1. **No Authentication Required**: The Market API is publicly accessible for V1
2. **Base URL**: Use `https://api.swipegame.io` for all requests
3. **Version**: All endpoints use `/v1/` prefix

### Best Practices

1. **Cache Instrument Data**: Instruments are reference data that rarely change. Cache responses for at least 5 minutes.

2. **Use active_only Filter**: When populating trading UI, use `?active_only=true` to ensure only tradeable instruments are shown.

3. **Handle Default Instrument**: The instrument with `is_default: true` (Vol100) should be pre-selected in the UI.

4. **Error Handling**: Always check for error responses and display user-friendly messages.

### Example: Populating Settings Dropdown

```dart
// Flutter/Dart example
Future<List<Instrument>> fetchInstruments() async {
  final response = await http.get(
    Uri.parse('https://api.swipegame.io/v1/instruments?active_only=true'),
    headers: {'Accept': 'application/json'},
  );
  
  if (response.statusCode == 200) {
    final data = jsonDecode(response.body);
    return (data['instruments'] as List)
        .map((i) => Instrument.fromJson(i))
        .toList();
  } else {
    throw ApiException.fromResponse(response);
  }
}
```

### Example: Finding Default Instrument

```dart
// Flutter/Dart example
Instrument getDefaultInstrument(List<Instrument> instruments) {
  return instruments.firstWhere(
    (i) => i.isDefault,
    orElse: () => instruments.first, // Fallback to first if no default
  );
}
```

---

## Requirements Coverage Matrix

| Requirement | Type | Covered By | Status |
|-------------|------|------------|--------|
| FEA-MK-Q2M | Feature | API-MK-L4R, API-MK-D7K | ✅ |
| US-UI-T28B | User Story | API-MK-L4R | ✅ |
| US-UI-T29C | User Story | API-MK-L4R | ✅ |
| US-UI-T30D | User Story | API-MK-L4R (is_default field) | ✅ |

---

## Changelog

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-01-19 | Archi | Initial API specification |
