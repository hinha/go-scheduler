# Architecture Comparison

## Before: Custom Cron-Based Scheduler

```
┌─────────────────────────────────────────────────┐
│           SchedulerManager                      │
│                                                 │
│  ┌──────────────┐  ┌──────────────┐            │
│  │ Cron (UTC)   │  │ Cron (Asia)  │  ...       │
│  └──────┬───────┘  └──────┬───────┘            │
│         │                 │                     │
│         └─────────┬───────┘                     │
│                   │                             │
│                   ▼                             │
│         Create Execution Record                 │
│                   │                             │
│                   ▼                             │
│         EnqueueHTTP (via asynq.Client)         │
└─────────────────┬───────────────────────────────┘
                  │
                  ▼
         ┌────────────────┐
         │  Asynq Queue   │ ─────► Worker
         │  (tenant:name) │
         └────────────────┘
```

## After: Native asynq.Scheduler

```
┌─────────────────────────────────────────────────┐
│           SchedulerManager                      │
│                                                 │
│  Registers schedules with asynq.Scheduler       │
│  (reload every 30s)                             │
└─────────────────┬───────────────────────────────┘
                  │
                  ▼
         ┌────────────────┐
         │ asynq.Scheduler│
         │                │
         │ - Manages cron │
         │ - Handles TZ   │
         └────────┬───────┘
                  │
                  ▼
         ┌────────────────┐
         │  Asynq Queue   │ ─────► Worker
         │  (tenant:name) │        (Creates Execution)
         └────────────────┘


Manual Runs:
         ┌────────────────┐
         │   API Request  │
         └────────┬───────┘
                  │
         Create Execution Record
                  │
                  ▼
         EnqueueHTTP (asynq.Client)
                  │
                  ▼
         ┌────────────────┐
         │  Asynq Queue   │ ─────► Worker
         │  (tenant:name) │        (Uses existing Execution)
         └────────────────┘
```

## Key Differences

### Before
- Custom cron management per timezone
- Execution records created before enqueueing
- Direct control over scheduling logic
- More code to maintain

### After
- Native asynq.Scheduler handles all scheduling
- Execution records created in worker (for scheduled tasks)
- Simplified management code
- Better performance and reliability
- Still uses asynq.Queue() for tenant isolation

## Benefits

1. **Simplified Code**: Removed complex timezone-based cron management
2. **Better Performance**: asynq's scheduler is optimized for distributed systems
3. **Native Integration**: Uses asynq's built-in features
4. **Maintained Compatibility**: Queue routing and execution tracking unchanged
5. **Easier Maintenance**: Less custom code to maintain
