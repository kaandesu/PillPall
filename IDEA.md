# IDEA.md

## PRODUCT

App call human. Remind human take vitamin. Track if human obey.

## CORE IDEA

Human forget pill. App no forget.
AI call human, ask, "you take pill?"
Human say yes or no. App remember.

## USER FLOW

1. Human signup
2. Human give phone number
3. Human make weekly schedule
   - what pill
   - what time
   - what day

4. Save schedule

## ACTION

At time, system wake up (cron brain)
AI call OR send email

AI say:

- you take pill?
- wait answer

AI understand answer
AI write result

## TRACKING

If yes → mark done
If no → mark missed

Store all days
Show progress in app

## UI

Landing page look cool
App dashboard simple

Show:

- today pills
- past history
- green = done
- red = missed

## AI JOB

- call human
- talk simple
- understand answer
- summarize short
- send data to backend

## BACKEND

- user account
- schedule storage
- call scheduler (cron)
- AI call trigger
- save results

## FRONTEND

- signup/login
- schedule builder
- dashboard
- history view

## EXTRA

- email option if no call
- notifications
- streak count

## GOAL

Make human take vitamin
Make human consistent
App like accountability buddy
