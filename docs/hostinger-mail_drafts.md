## hostinger-mail drafts

Drafts commands

```
hostinger-mail drafts [flags]
```

### Options

```
  -h, --help[=true|false]   help for drafts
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

* [hostinger-mail](hostinger-mail.md)	 - Hostinger Mail API Command Line Interface
* [hostinger-mail drafts create](hostinger-mail_drafts_create.md)	 - Create draft
* [hostinger-mail drafts update](hostinger-mail_drafts_update.md)	 - Update draft

