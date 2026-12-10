## hostinger-mail drafts update

Update draft

### Synopsis

Replace a draft in the Drafts folder of the managed mailbox with new content. The body is the complete new draft, not a patch: a field left out is empty in the result, attachments included. The draft gets a new uid, returned in the response, and the uid in the path stops existing, so use the returned uid for any later call. Nothing is delivered to the recipients.

JSON flags take inline JSON, @file.json, or - to read stdin. Example values:

  --attachments
    [
      {
        "cid": "logo",
        "content": "JVBERi0xLjQK...",
        "contentType": "application/pdf",
        "encoding": "base64",
        "filename": "invoice.pdf"
      }
    ]

```
hostinger-mail drafts update <mailbox-resource-id> <uid> [flags]
```

### Examples

```
  hostinger-mail drafts update my-mailbox-resource-id 1234567
```

### Options

```
      --attachments string   Files to attach, at most 100 and 30 MiB for the whole message. Inline images set cid; regular attachments omit it. (JSON, @file or -; shape in the help above)
      --bcc strings          Blind-carbon-copy recipient email addresses.
      --cc strings           Carbon-copy recipient email addresses.
      --displayname string   Sender display name shown in the From header alongside the mailbox address.
  -h, --help[=true|false]    help for update
      --html string          HTML body. Inline images are referenced via cid: URLs matching attachment cid values. text and html together are limited to 2 MiB.
      --subject string       Message subject line.
      --text string          Plain-text body. text and html together are limited to 2 MiB.
      --to strings           Primary recipient email addresses.
```

### Options inherited from parent commands

```
      --config string           Config file (default is $HOME/.hostinger-mail.yaml)
      --dry-run[=true|false]    Print the request as a curl command instead of sending it
  -o, --format string           Output format: table|json|yaml|tree (default: table on a terminal, json when piped)
      --jq string               Filter the JSON response with a jq expression, e.g. '.data[].id'
      --no-input[=true|false]   Never prompt; fail when an argument, flag or confirmation is missing
      --verbose[=true|false]    Print the config file used and each HTTP request to stderr
```

### SEE ALSO

* [hostinger-mail drafts](hostinger-mail_drafts.md)	 - Drafts commands

