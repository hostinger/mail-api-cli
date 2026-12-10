package drafts

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/hostinger/mail-api-cli/api"
	"github.com/hostinger/mail-api-cli/output"
	"github.com/hostinger/mail-api-cli/utils"
	"github.com/spf13/cobra"
)

var CreateCmd = &cobra.Command{
	Use:               "create <mailbox-resource-id>",
	Short:             "Create draft",
	Long:              "Save a message to the Drafts folder of the managed mailbox without sending it. Use it instead of sending when a person should review the message first: they open the draft in their mail client, edit it if needed and send it themselves. Nothing is delivered to the recipients. The response gives the uid and folder of the draft, which address it on the message endpoints.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --attachments\n    [\n      {\n        \"cid\": \"logo\",\n        \"content\": \"JVBERi0xLjQK...\",\n        \"contentType\": \"application/pdf\",\n        \"encoding\": \"base64\",\n        \"filename\": \"invoice.pdf\"\n      }\n    ]",
	Example:           "  hostinger-mail drafts create my-mailbox-resource-id",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := createBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().CreateDraftWithBodyWithResponse(ctx, args[0], "application/json", bytes.NewReader(payload))
			if err != nil {
				return nil, 0, err
			}
			return r.Body, r.StatusCode(), nil
		}
		respBody, status, err := call(cmd.Context())
		if err != nil {
			return err
		}
		return output.Format(cmd, respBody, status)
	},
}

func init() {
	utils.RegisterArgs(CreateCmd, utils.StringArg("mailbox-resource-id"))
	CreateCmd.Flags().StringP("attachments", "", "", "Files to attach, at most 100 and 30 MiB for the whole message. Inline images set cid; regular attachments omit it. (JSON, @file or -; shape in the help above)")
	CreateCmd.Flags().StringSliceP("bcc", "", nil, "Blind-carbon-copy recipient email addresses.")
	CreateCmd.Flags().StringSliceP("cc", "", nil, "Carbon-copy recipient email addresses.")
	CreateCmd.Flags().StringP("displayname", "", "", "Sender display name shown in the From header alongside the mailbox address.")
	CreateCmd.Flags().StringP("html", "", "", "HTML body. Inline images are referenced via cid: URLs matching attachment cid values. text and html together are limited to 2 MiB.")
	CreateCmd.Flags().StringP("subject", "", "", "Message subject line.")
	CreateCmd.Flags().StringP("text", "", "", "Plain-text body. text and html together are limited to 2 MiB.")
	CreateCmd.Flags().StringSliceP("to", "", nil, "Primary recipient email addresses.")
	CreateCmd.RegisterFlagCompletionFunc("attachments", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	CreateCmd.RegisterFlagCompletionFunc("bcc", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("cc", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("displayname", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("html", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("subject", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("text", cobra.NoFileCompletions)
	CreateCmd.RegisterFlagCompletionFunc("to", cobra.NoFileCompletions)
}

func createBody(cmd *cobra.Command) (map[string]any, error) {
	body := map[string]any{}
	if cmd.Flags().Changed("attachments") {
		attachmentsVal, _ := cmd.Flags().GetString("attachments")
		attachmentsValJSON, err := utils.JSONValue(attachmentsVal, "attachments")
		if err != nil {
			return nil, err
		}
		body["attachments"] = attachmentsValJSON
	}
	if cmd.Flags().Changed("bcc") {
		v, _ := cmd.Flags().GetStringSlice("bcc")
		body["bcc"] = v
	}
	if cmd.Flags().Changed("cc") {
		v, _ := cmd.Flags().GetStringSlice("cc")
		body["cc"] = v
	}
	if cmd.Flags().Changed("displayname") {
		v, _ := cmd.Flags().GetString("displayname")
		body["displayName"] = v
	}
	if cmd.Flags().Changed("html") {
		v, _ := cmd.Flags().GetString("html")
		body["html"] = v
	}
	if cmd.Flags().Changed("subject") {
		v, _ := cmd.Flags().GetString("subject")
		body["subject"] = v
	}
	if cmd.Flags().Changed("text") {
		v, _ := cmd.Flags().GetString("text")
		body["text"] = v
	}
	if cmd.Flags().Changed("to") {
		v, _ := cmd.Flags().GetStringSlice("to")
		body["to"] = v
	}
	return body, nil
}
