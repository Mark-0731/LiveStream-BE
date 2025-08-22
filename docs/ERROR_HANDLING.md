# Professional Error Handling System

## Overview

We have implemented a **professional error handling system** that separates **frontend-friendly messages** from **internal logging details**. This ensures users see clean, helpful error messages while developers get detailed debugging information in logs.

## Key Features

### ✅ **Frontend-Friendly Messages**
- Clean, user-friendly error messages
- Structured error codes for programmatic handling
- Additional details when helpful for user actions
- Consistent response format

### ✅ **Internal Logging**  
- Detailed error information for debugging
- File and line number tracking
- Request context (user ID, request ID, method, path)
- Raw error messages from services/database

### ✅ **Structured Error Codes**
- Categorized error codes (validation, auth, resources, etc.)
- HTTP status codes automatically mapped
- Easy to handle programmatically in frontend

## Error Response Structure

### Frontend receives:
```json
{
  "success": false,
  "error": {
    "code": "INVALID_INPUT",
    "message": "Validation failed for field 'email': invalid email format",
    "details": {
      "field": "email",
      "reason": "invalid email format"
    },
    "status_code": 400,
    "timestamp": "2025-01-08T10:30:00Z"
  },
  "timestamp": "2025-01-08T10:30:00Z",
  "request_id": "req-123456"
}
```

### Backend logs:
```
[WARN] INVALID_INPUT - Validation failed for field 'email': invalid email format | InternalError: invalid email format: not a valid email address | Method: POST, Path: /api/v1/users/register, UserID: user123, RequestID: req-123456 | Location: user.go:52 | FrontendDetails: map[field:email reason:invalid email format]
```

## Usage Examples

### 1. **Basic Error Handling**
```go
// OLD WAY (Junior Developer Style)
if err := c.ShouldBindJSON(&req); err != nil {
    utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request data", err.Error())
    return
}

// NEW WAY (Professional Style)
if err := c.ShouldBindJSON(&req); err != nil {
    utils.Error.BadRequest("Invalid request data").
        WithInternalError(err.Error()).
        LogAndRespond(c)
    return
}
```

### 2. **Validation Errors**
```go
// OLD WAY
if req.Username == "" {
    utils.ErrorResponse(c, http.StatusBadRequest, "Username is required", "")
    return
}

// NEW WAY
if req.Username == "" {
    utils.Error.MissingField("username").LogAndRespond(c)
    return
}

// Complex validation
if len(req.Username) < 3 {
    utils.Error.ValidationError("username", "must be at least 3 characters long").LogAndRespond(c)
    return
}
```

### 3. **Service Layer Errors**
```go
// OLD WAY
user, err := uc.userService.CreateUser(req.Username, req.Email, req.Password, req.Role)
if err != nil {
    utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err.Error())
    return
}

// NEW WAY - Frontend gets clean message, logs get details
user, err := uc.userService.CreateUser(req.Username, req.Email, req.Password, req.Role)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "already exists"):
        utils.Error.Conflict("User with this email or username already exists").
            WithInternalError(err.Error()).LogAndRespond(c)
    case strings.Contains(err.Error(), "invalid email"):
        utils.Error.ValidationError("email", "invalid email format").
            WithInternalError(err.Error()).LogAndRespond(c)
    default:
        utils.Error.InternalError("Failed to create user account").
            WithInternalError(err.Error()).LogAndRespond(c)
    }
    return
}
```

### 4. **Business Logic Errors**
```go
// OLD WAY
if stream.Status != "live" {
    utils.ErrorResponse(c, http.StatusBadRequest, "Stream is not live", "")
    return
}

// NEW WAY
if stream.Status != "live" {
    utils.Error.StreamNotLive(streamID).LogAndRespond(c)
    return
}
```

### 5. **Pagination Responses**
```go
// OLD WAY
response := map[string]any{
    "streams": streams,
    "total": total,
    "page": page,
    "limit": limit,
    "total_pages": (total + int64(limit) - 1) / int64(limit),
}
utils.SuccessResponse(c, "Streams retrieved successfully", response)

// NEW WAY
pagination := utils.NewPagination(page, limit, total)
utils.Response.Paginated(c, "Streams retrieved successfully", streams, pagination)
```

## Error Categories

### **Validation Errors (1000-1999)**
- `INVALID_INPUT`: General input validation failure
- `MISSING_FIELD`: Required field is missing  
- `INVALID_FORMAT`: Wrong format (email, phone, etc.)
- `VALUE_OUT_OF_RANGE`: Value outside acceptable range

### **Authentication & Authorization (2000-2999)**
- `UNAUTHORIZED`: User not authenticated
- `FORBIDDEN`: User lacks permission  
- `TOKEN_EXPIRED`: Auth token expired
- `TOKEN_INVALID`: Auth token malformed

### **Resource Errors (3000-3999)**
- `RESOURCE_NOT_FOUND`: Requested resource doesn't exist
- `RESOURCE_ALREADY_EXISTS`: Duplicate resource creation
- `RESOURCE_CONFLICT`: Resource state conflict

### **Business Logic (4000-4999)**
- `STREAM_NOT_LIVE`: Stream operation requires live status
- `PAYMENT_FAILED`: Payment processing error
- `OPERATION_FAILED`: Business operation failed

### **System Errors (5000-5999)**
- `INTERNAL_ERROR`: Unexpected server error
- `DATABASE_ERROR`: Database operation failed
- `SERVICE_UNAVAILABLE`: Service temporarily unavailable

## Migration Checklist

### ✅ **Step 1: Replace ErrorResponse calls**
```bash
# Find all old error responses
grep -r "utils.ErrorResponse" controllers/

# Replace with new error handling
utils.Error.BadRequest("message").WithInternalError(err.Error()).LogAndRespond(c)
```

### ✅ **Step 2: Replace SuccessResponse calls**  
```bash
# Find all old success responses
grep -r "utils.SuccessResponse" controllers/

# Replace with new response utilities
utils.Response.Success(c, "message", data)
```

### ✅ **Step 3: Add Pagination Support**
```go
// For paginated endpoints
utils.Response.Paginated(c, "message", data, pagination)

// For list endpoints
utils.Response.List(c, "message", data, count, &total)
```

### ✅ **Step 4: Update Frontend Error Handling**
```javascript
// Frontend can now handle structured errors
try {
  const response = await api.post('/users', userData);
} catch (error) {
  const errorInfo = error.response.data.error;
  
  // Handle specific error codes
  if (errorInfo.code === 'MISSING_FIELD') {
    showFieldError(errorInfo.details.field, errorInfo.message);
  } else if (errorInfo.code === 'RESOURCE_ALREADY_EXISTS') {
    showConflictMessage(errorInfo.message);
  } else {
    showGenericError(errorInfo.message);
  }
}
```

## Benefits

### 🎯 **For Frontend Developers**
- Clean, consistent error messages
- Structured error codes for programmatic handling  
- Helpful validation details for form errors
- Professional user experience

### 🔧 **For Backend Developers**
- Detailed logging for debugging
- File/line tracking for quick issue location
- Request context for investigation
- Separation of concerns

### 👥 **For Users**
- Clear, actionable error messages
- No technical jargon or stack traces
- Consistent experience across the application

### 📊 **For Operations**
- Structured logs for monitoring
- Error categorization for analytics
- Request tracing for debugging
- Performance insights

This professional error handling system transforms junior-level error responses into enterprise-grade error management! 🚀
