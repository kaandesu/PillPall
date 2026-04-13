# NEEDS.md

Items needed for full functionality. The app works without these — features fall back to mock/disabled mode.

---

## Email Sending (currently: mock mode)

Without SMTP config, the cron service logs reminders to stdout instead of emailing them.

Add these to your `.env`:

```env
SMTP_HOST=smtp.gmail.com       # or your SMTP provider
SMTP_PORT=587                  # 587 for STARTTLS (default), 465 needs code change for TLS
SMTP_USER=you@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=pillpal@yourdomain.com
FRONTEND_URL=http://localhost:3000   # base URL used to build /confirm/<token> links in emails
```

**Gmail setup**: Enable 2FA → generate an App Password (not your regular password) → use that as `SMTP_PASSWORD`.

**Recommended providers**: Resend, Mailgun, SendGrid (all support SMTP relay with free tiers).

---

## Phone Calling (not implemented)

The IDEA.md mentions AI calling users. This requires Twilio (or similar) and is not implemented.

To add voice calls later:
- `TWILIO_ACCOUNT_SID=ACxxxxx`
- `TWILIO_AUTH_TOKEN=xxxxx`
- `TWILIO_FROM_NUMBER=+15550000000`

A Twilio call handler would go in `internal/services/call_service.go` and be triggered from the cron service alongside (or instead of) email.

---

## Optional: Frontend URL for production

```env
FRONTEND_URL=https://your-app.com
```

This is used to build the `/confirm/<token>` links in reminder emails. Defaults to `http://localhost:3000`.
