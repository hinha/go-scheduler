# Migration to asynq.Scheduler

## Overview

This document describes the migration from a custom cron-based scheduler (using robfig/cron) to asynq's built-in Scheduler.

## Changes Made

### 1. AsynqSchedulerPort (`internal/repository/redis/asynq_scheduler.go`)

**Previous Implementation:**
- Used only `asynq.Client` for enqueuing tasks
- Tasks were enqueued immediately when cron triggered them

**New Implementation:**
- Uses both `asynq.Scheduler` and `asynq.Client`
  - `asynq.Scheduler` for periodic task scheduling (cron-based)
  - `asynq.Client` for immediate task enqueueing (manual runs)
- Added `RegisterSchedule()` method to register cron schedules with asynq.Scheduler
- Added `UnregisterSchedule()` method to remove schedules
- Tracks registered schedules to manage re-registration during reloads
- **Still uses `asynq.Queue()` option** to specify tenant-specific queues

**Timezone Support:**
- Uses `CRON_TZ=<timezone> <cron_spec>` format for non-UTC timezones
- This is supported by robfig/cron which asynq uses internally

### 2. SchedulerManager (`internal/delivery/scheduler/manager.go`)

**Previous Implementation:**
- Managed multiple robfig/cron instances (one per timezone)
- Created execution records before enqueueing tasks
- Directly enqueued tasks using SchedulerPort.EnqueueHTTP()

**New Implementation:**
- Simplified to just register/unregister schedules with asynq.Scheduler
- No longer manages cron instances
- Delegates all scheduling to asynq.Scheduler via AsynqSchedulerPort
- Still reloads schedules every 30 seconds from database

### 3. HTTPTaskHandler (`internal/delivery/worker/http_task_handler.go`)

**Previous Implementation:**
- Expected execution records to already exist
- Retrieved execution by ID

**New Implementation:**
- Checks if execution record exists (ExecutionID > 0)
- For scheduled tasks (ExecutionID = 0), creates execution record
- For manual runs (ExecutionID > 0), retrieves existing execution record
- This supports both scheduled and manual task execution

### 4. Main Application (`cmd/server/main.go`)

**Previous Implementation:**
- Initialized only asynq.Client
- Started only asynq.Server

**New Implementation:**
- Initializes asynq.Scheduler in addition to asynq.Client
- Starts asynq.Scheduler in a separate goroutine
- Properly shuts down scheduler on application exit

## Database Changes

**NO DATABASE MIGRATIONS REQUIRED**

The existing database schema is sufficient:
- `schedules` table: No changes needed
- `executions` table: No changes needed
- All existing fields (queue, cron, timezone, etc.) are still used

## Key Benefits

1. **Native Integration**: Uses asynq's built-in scheduling capabilities
2. **Better Performance**: Asynq's scheduler is optimized for distributed systems
3. **Simplified Code**: Removed custom cron management logic
4. **Consistent Behavior**: Queue handling remains the same using `asynq.Queue()` option
5. **Timezone Support**: Maintains support for per-schedule timezones

## Backward Compatibility

- All existing schedules continue to work without changes
- Queue routing remains the same (tenant:queue format)
- Execution records are created the same way
- Task retry and timeout behavior unchanged

## Testing Recommendations

1. Verify scheduled tasks execute at correct times
2. Test timezone-specific schedules
3. Verify manual runs still work (RunNow API)
4. Check multi-tenant queue isolation
5. Test schedule reload functionality
6. Verify retry and timeout policies
