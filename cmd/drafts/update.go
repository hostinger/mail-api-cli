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

var UpdateCmd = &cobra.Command{
	Use:               "update <mailbox-resource-id> <uid>",
	Short:             "Update draft",
	Long:              "Replace a draft in the Drafts folder of the managed mailbox with new content. The body is the complete new draft, not a patch: a field left out is empty in the result, attachments included. The draft gets a new uid, returned in the response, and the uid in the path stops existing, so use the returned uid for any later call. Nothing is delivered to the recipients.\n\nJSON flags take inline JSON, @file.json, or - to read stdin. Example values:\n\n  --attachments\n    [\n      {\n        \"cid\": \"logo\",\n        \"content\": \"JVBERi0xLjQK...\",\n        \"contentType\": \"application/pdf\",\n        \"encoding\": \"base64\",\n        \"filename\": \"invoice.pdf\"\n      }\n    ]",
	Example:           "  hostinger-mail drafts update my-mailbox-resource-id 1234567",
	ValidArgsFunction: cobra.NoFileCompletions,
	RunE: func(cmd *cobra.Command, args []string) error {
		args = utils.PromptedArgs(cmd, args)
		body, err := updateBody(cmd)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		call := func(ctx context.Context) ([]byte, int, error) {
			r, err := api.Request().UpdateDraftWithBodyWithResponse(ctx, args[0], utils.StringToInt(args[1]), "application/json", bytes.NewReader(payload))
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
	utils.RegisterArgs(UpdateCmd, utils.StringArg("mailbox-resource-id"), utils.IntArg("uid"))
	UpdateCmd.Flags().StringP("attachments", "", "", "Files to attach, at most 100 and 30 MiB for the whole message. Inline images set cid; regular attachments omit it. (JSON, @file or -; shape in the help above)")
	UpdateCmd.Flags().StringSliceP("bcc", "", nil, "Blind-carbon-copy recipient email addresses.")
	UpdateCmd.Flags().StringSliceP("cc", "", nil, "Carbon-copy recipient email addresses.")
	UpdateCmd.Flags().StringP("displayname", "", "", "Sender display name shown in the From header alongside the mailbox address.")
	UpdateCmd.Flags().StringP("html", "", "", "HTML body. Inline images are referenced via cid: URLs matching attachment cid values. text and html together are limited to 2 MiB.")
	UpdateCmd.Flags().StringP("subject", "", "", "Message subject line.")
	UpdateCmd.Flags().StringP("text", "", "", "Plain-text body. text and html together are limited to 2 MiB.")
	UpdateCmd.Flags().StringSliceP("to", "", nil, "Primary recipient email addresses.")
	UpdateCmd.RegisterFlagCompletionFunc("attachments", cobra.FixedCompletions(nil, cobra.ShellCompDirectiveDefault))
	UpdateCmd.RegisterFlagCompletionFunc("bcc", cobra.NoFileCompletions)
	UpdateCmd.RegisterFlagCompletionFunc("cc", cobra.NoFileCompletions)
	UpdateCmd.RegisterFlagCompletionFunc("displayname", cobra.NoFileCompletions)
	UpdateCmd.RegisterFlagCompletionFunc("html", cobra.NoFileCompletions)
	UpdateCmd.RegisterFlagCompletionFunc("subject", cobra.NoFileCompletions)
	UpdateCmd.RegisterFlagCompletionFunc("text", cobra.NoFileCompletions)
	UpdateCmd.RegisterFlagCompletionFunc("to", cobra.NoFileCompletions)
}

func updateBody(cmd *cobra.Command) (map[string]any, error) {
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
