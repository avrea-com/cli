// Command prose and semantic parameter descriptions. Maintain these with the command implementation.
package commands

import (
	"strings"

	"github.com/avrea-com/cli/docgen"
)

// The three ways help says how a group is named, which matchGroup decides:
// groupNaming for a GROUP argument, groupOptionHelp as a paragraph for a
// command whose --group option names one, and groupOptionNaming as the short
// form inside one option's help line.

// groupNaming explains GROUP and the other options that name a group.
const groupNaming = "GROUP is a group ID (grp-...), the group's path from the root group,\n" +
	"such as Organization/Platform/CI, or the end of a path when only one\n" +
	"group has it, such as Platform/CI.\n"

// groupOptionHelp states how --group selects a group, as a help paragraph.
const groupOptionHelp = "--group takes a group ID or a group's path as `avr group list` shows it,\n" +
	"such as Organization/Platform/CI. Names compare without case. A value equal to\n" +
	"one group's whole path selects that group; otherwise the end of a path,\n" +
	"such as Platform/CI or a group name like CI, must select exactly one\n" +
	"group. A value that names different groups with and without the\n" +
	"slashes around it needs the group ID.\n"

// groupOptionNaming is groupNaming in short, for one option's help line and
// for errors about a value that names no group.
const groupOptionNaming = "a group ID (grp-...), a path, or a name or other end of a path only one group has"

// groupNamed says how a write reports the group it resolved.
const groupNamed = "The result names the group that was resolved. Given by name or path, it\n" +
	"shows the group's path beside its ID, and --json '*' holds the path in\n" +
	"group_path beside group_id. Given by ID, it shows the ID alone.\n"

// groupChangeNaming says how a change to a group's members or administrators
// names a person.
const groupChangeNaming = "A change names each MEMBER by user ID (usr-...), @me for yourself, or an\n" +
	"email address the member verified. Display names are not accepted:\n" +
	"members choose them, so one can match the wrong person. `avr auth\n" +
	"status` shows your user ID.\n"

// groupMemberNaming says where a change reads its members from.
const groupMemberNaming = "Name each MEMBER by user ID (usr-...), @me or a verified email address,\n" +
	"as arguments or one per line with --file, where a line starting with #\n" +
	"is a comment unless it is an email address, such as #ops@example.com.\n"

// groupMemberAsks says that a change lists the members and asks first.
const groupMemberAsks = "Lists the members and asks first unless --yes is passed; reading\n" +
	"members from standard input (--file -) needs --yes.\n"

func groupParameters(extra ...docgen.Parameter) []docgen.Parameter {
	return append(append([]docgen.Parameter{serviceTokenOrgParameter()}, extra...), serviceTokenJSONParameters()...)
}

func groupTextOption(name, label, help string) docgen.Parameter {
	return docgen.Parameter{Param: docgen.Param{Name: strings.ReplaceAll(name, "-", "_"), Kind: "option", Opts: []string{"--" + name}, Type: "text", Nargs: 1, Help: descriptionText(help)}, Label: "--" + name + " " + label, CompletionKind: "String"}
}

// groupRequired marks an option required, in the generated reference and,
// with the suffix, in terminal help.
func groupRequired(p docgen.Parameter) docgen.Parameter {
	p.Required = true
	p.Suffix += "  [required]"
	return p
}

func groupYesOption(help string) docgen.Parameter {
	return docgen.Parameter{Param: docgen.Param{Name: "yes", Kind: "option", Opts: []string{"-y", "--yes"}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText(help)}, CompletionKind: "Bool"}
}

func groupDescription(path string) docgen.Description {
	switch path {
	case "avr group list":
		return docgen.Description{
			Help: "List the organization's groups by path.\n" +
				"\n" +
				"A group's path is the display names from the root group down, joined\n" +
				"with /, such as Organization/Platform/CI; a parent is listed before its\n" +
				"children. Pass a group's ID or path to --group when you create or list\n" +
				"service tokens.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group list\n" +
				"    avr group list --json group_id,path --jq '.[].path'\n" +
				"\n" +
				jsonFieldsHelp(groupFields),
			Short: "List the organization's groups by path.",
			Parameters: groupParameters(
				docgen.Parameter{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max groups to return."), ShowDefault: true, Default: 50}, Suffix: "  [default: 50; x>=1]", CompletionKind: "IntRange"},
			),
		}
	case "avr group view":
		return docgen.Description{
			Help: "Show a group's details and path.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group view Organization/Platform\n" +
				"    avr group view Platform/CI --json group_id,member_count\n" +
				"\n" +
				jsonFieldsHelp(groupFields),
			Short:      "Show a group's details and path.",
			Parameters: groupParameters(),
		}
	case "avr group create":
		return docgen.Description{
			Help: "Create a group below a parent group.\n" +
				"\n" +
				"NAME is the new group's name, unique below its parent. --parent names\n" +
				"the parent like GROUP in other group commands; the root group,\n" +
				"Organization unless renamed, takes groups at the top of the tree.\n" +
				"\n" +
				"The result names the parent that was resolved. When --parent gave a\n" +
				"name or path it shows the parent's path and the new group's path, and\n" +
				"--json '*' holds them in parent_path, beside parent_id, and in path;\n" +
				"group_id is the new group.\n" +
				"\n" +
				"Each create sends an idempotency key, printed to standard error before\n" +
				"the request. If the response is lost, rerun the same command with\n" +
				"--idempotency-key KEY: it returns the group that create made instead of\n" +
				"making a second one. A key belongs to one parent, name and label.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group create Platform --parent Organization\n" +
				"    avr group create CI --parent Organization/Platform --label runners\n" +
				"\n" +
				jsonFieldsHelp(groupCreateFields),
			Short: "Create a group below a parent group.",
			Parameters: groupParameters(
				groupRequired(groupTextOption("parent", "GROUP", "The parent group: "+groupOptionNaming+".")),
				groupTextOption("label", "TEXT", "A short label shown with the group."),
				docgen.Parameter{Param: docgen.Param{Name: "idempotency_key", Kind: "option", Opts: []string{"--idempotency-key"}, Type: "uuid", Nargs: 1, Help: descriptionText("Resume an earlier create with the key it printed.")}, CompletionKind: "UUID"},
			),
		}
	case "avr group edit":
		return docgen.Description{
			Help: "Rename a group or change its label.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"The result names the group that was resolved. Given by name or path, it\n" +
				"shows the group's path after the edit, built from its parents as read\n" +
				"before it, and --json '*' holds that in path beside group_id.\n" +
				"\n" +
				"Only the options you pass change; --label '' clears the label.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group edit Platform/CI --name Builds\n" +
				"    avr group edit Platform/CI --label ''\n" +
				"\n" +
				jsonFieldsHelp(groupFields),
			Short: "Rename a group or change its label.",
			Parameters: groupParameters(
				groupTextOption("name", "TEXT", "The group's new name."),
				groupTextOption("label", "TEXT", "The group's new label; an empty value clears it."),
			),
		}
	case "avr group delete":
		return docgen.Description{
			Help: "Delete an empty group.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Asks first unless --yes is passed. A group that still has subgroups,\n" +
				"members, a service token that is not revoked or expired, VMs its\n" +
				"service tokens created, a vCPU limit, suspended members or workflows\n" +
				"whose jobs are charged to it is not deleted. The error names each vCPU\n" +
				"limit, suspended member and workflow in a repository you can read, at\n" +
				"most 100 workflows at a time and counting the rest, with the command\n" +
				"that clears it: `avr group limit clear`, `avr group suspension clear`\n" +
				"or `avr workflow group clear`. A group its SAML group\n" +
				"mappings own can be deleted once `avr org saml mapping remove` has\n" +
				"removed them; `avr org saml mapping list` shows them. The command\n" +
				"clears none of these itself.\n" +
				"\n" +
				"Deleting a group also removes the resource access it grants, and stops\n" +
				"charging it for workflows of repositories that are no longer installed.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group delete Platform/CI\n" +
				"    avr group delete grp-0123456789abcdef0123456789abcdef --yes\n" +
				"\n" +
				jsonFieldsHelp(groupDeleteFields),
			Short: "Delete an empty group.",
			Parameters: groupParameters(
				groupYesOption("Delete without asking."),
			),
		}
	case "avr group member":
		return docgen.Description{
			Help: "List, add and remove a group's members.\n" +
				"\n" +
				groupChangeNaming,
			Short:    "List, add and remove a group's members.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Add members to a group.", AutoShort: true},
				{Name: "list", Description: "List a group's direct members.", AutoShort: true},
				{Name: "remove", Description: "Remove members from a group.", AutoShort: true},
			},
		}
	case "avr group member list":
		return docgen.Description{
			Help: "List a group's direct members.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Members of subgroups are listed with the subgroup.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group member list Platform/CI\n" +
				"    avr group member list Platform/CI -L 1000 --json user_id,email\n" +
				"\n" +
				jsonFieldsHelp(groupMemberFields),
			Short: "List a group's direct members.",
			Parameters: groupParameters(
				docgen.Parameter{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max members to return."), ShowDefault: true, Default: 100}, Suffix: "  [default: 100; x>=1]", CompletionKind: "IntRange"},
			),
		}
	case "avr group member add", "avr group member remove":
		verb, short, extra, yes := "adds", "Add members to a group.", "", ""
		if path == "avr group member remove" {
			verb, short, extra, yes = "removes", "Remove members from a group.", groupMemberAsks, "Remove without asking."
		}
		command := path[len("avr "):]
		return docgen.Description{
			Help: short + "\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				groupMemberNaming +
				"The command " + verb + " them all in one change, up to 250, and reports\n" +
				"each member's result; a member already in the state asked for counts\n" +
				"as done, so a rerun is safe.\n" +
				extra +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr " + command + " Platform/CI @me\n" +
				"    avr " + command + " Platform/CI usr-0123456789abcdef0123456789abcdef\n" +
				"    avr " + command + " Platform/CI --file members.txt\n" +
				"\n" +
				jsonFieldsHelp(groupMemberResultFields),
			Short:      short,
			Parameters: groupParameters(groupMemberOptions(yes)...),
		}
	case "avr group admin":
		return docgen.Description{
			Help: "List, add and remove a group's administrators.\n" +
				"\n" +
				"An administrator of a group administers it and every group below it,\n" +
				"so a group's administrators include those of the groups above it.\n" +
				"\n" +
				groupChangeNaming,
			Short:    "List, add and remove a group's administrators.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Add administrators to a group.", AutoShort: true},
				{Name: "list", Description: "List a group's administrators, direct and inherited.", AutoShort: true},
				{Name: "remove", Description: "Remove administrators from a group.", AutoShort: true},
			},
		}
	case "avr group admin list":
		return docgen.Description{
			Help: "List a group's administrators, direct and inherited.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Each row names the group whose administrator grant gives the authority,\n" +
				"by path and ID: the group itself, or a group above it for an inherited\n" +
				"administrator. Each person is listed once, with the topmost group that\n" +
				"grants them the role, so a direct grant on this group does not show\n" +
				"beside one from a group above. Any member of the organization may read\n" +
				"the list, to find whom to ask for access.\n" +
				"\n" +
				"While the group or a group above it is suspended, the list shows the\n" +
				"administrators who can lift the suspension: those of the nearest active\n" +
				"group above the suspended one.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group admin list Platform/CI\n" +
				"    avr group admin list Platform/CI --json user_id,granting_group_path,inherited\n" +
				"\n" +
				jsonFieldsHelp(groupAdminFields),
			Short:      "List a group's administrators, direct and inherited.",
			Parameters: groupParameters(),
		}
	case "avr group admin add", "avr group admin remove":
		short, result := "Add administrators to a group.", "Each becomes a member of the group too. A member who is already a\n"+
			"direct administrator counts as done, so a rerun is safe.\n"
		yes := "Add without asking."
		if path == "avr group admin remove" {
			short, result = "Remove administrators from a group.", "Removing takes away the direct administrator role only: the person\n"+
				"stays a member of the group, and authority inherited from a group above\n"+
				"it remains, which the result notes and `avr group admin list` shows. A\n"+
				"member who is not a direct administrator counts as done, so a rerun is\n"+
				"safe.\n"
			yes = "Remove without asking."
		}
		command := path[len("avr "):]
		return docgen.Description{
			Help: short + "\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				groupMemberNaming +
				"The command sends them all in one change and reports each member's\n" +
				"result. The API limits how many members one change takes and refuses a\n" +
				"larger change whole; split the list then.\n" +
				result +
				groupMemberAsks +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr " + command + " Platform/CI ada@example.com\n" +
				"    avr " + command + " Platform/CI usr-0123456789abcdef0123456789abcdef --yes\n" +
				"    avr " + command + " Platform/CI --file admins.txt\n" +
				"\n" +
				jsonFieldsHelp(groupMemberResultFields),
			Short:      short,
			Parameters: groupParameters(groupMemberOptions(yes)...),
		}
	case "avr group grant":
		return docgen.Description{
			Help: "List, add and remove a group's resource grants.\n" +
				"\n" +
				"A grant gives a group's members, and the members of its subgroups, a\n" +
				"level of access to one object or to every object of a type: read, write\n" +
				"or admin on VMs and on repositories hosted by Avrea, read on\n" +
				"installations and organization firewall rules. Access to a repository\n" +
				"on a code host follows the code host, not a grant.\n" +
				"\n" +
				"You can grant only access you hold yourself. A group's grants do not\n" +
				"list everyone with access: organization administrators and a VM's\n" +
				"creator reach objects without one, and the group's members also have\n" +
				"the grants of its parent groups. `avr org members access MEMBER`\n" +
				"explains what a member can reach and why.\n",
			Short:    "List, add and remove a group's resource grants.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Grant a group access to resources.", AutoShort: true},
				{Name: "list", Description: "List the grants a group holds, or the grants on one object.", AutoShort: true},
				{Name: "remove", Description: "Remove a group's grants.", AutoShort: true},
			},
		}
	case "avr group grant list":
		return docgen.Description{
			Help: "List the grants a group holds, or the grants on one object.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Pass GROUP for the grants the group holds itself, or one object option\n" +
				"for the grants on that object together with the grants on every object\n" +
				"of its type. Name a repository hosted by Avrea or an installation by\n" +
				"name or ID, a VM or a firewall rule by ID.\n" +
				"\n" +
				"You see the grants of the groups you manage. An organization\n" +
				"administrator sees them all, including the selections of personal\n" +
				"access tokens and service tokens, which the token commands change.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group grant list Platform/CI\n" +
				"    avr group grant list --vm cvm-0123456789abcdef0123456789abcdef\n" +
				"    avr group grant list Platform/CI --json resource_type,resource_id,access_level\n" +
				"\n" +
				jsonFieldsHelp(groupGrantFields),
			Short: "List the grants a group holds, or the grants on one object.",
			Parameters: groupParameters(append(groupGrantParameters("list"),
				docgen.Parameter{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max grants to return."), ShowDefault: true, Default: 100}, Suffix: "  [default: 100; x>=1]", CompletionKind: "IntRange"},
			)...),
		}
	case "avr group grant add":
		return docgen.Description{
			Help: "Grant a group access to resources.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Name a VM or a repository hosted by Avrea with its level after a\n" +
				"colon: read, write or admin. A VM needs its level; a repository\n" +
				"without one is granted at read. Installations and organization\n" +
				"firewall rules take read only. A type-wide option grants every object\n" +
				"of the type, including later ones, at the level it is given;\n" +
				"--all-firewall-rules grants read. The API refuses a level a type does\n" +
				"not take, and never grants above the access you hold yourself.\n" +
				"\n" +
				"The command sends every grant in one change and reports each one's\n" +
				"result. A grant the group already holds on the same object is replaced\n" +
				"at the new level, and one already at that level counts as done. When\n" +
				"two people change the same grant, the last one wins, so a rerun also\n" +
				"replaces a level someone else set in between.\n" +
				"\n" +
				"Without --yes the command reads the group's grants first, then lists\n" +
				"the changes and asks when one lowers a level, or gives admin or a\n" +
				"type-wide level the group does not already hold. A grant already at\n" +
				"its level does not ask and is still sent.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group grant add Platform/CI --vm cvm-0123456789abcdef0123456789abcdef:write\n" +
				"    avr group grant add Platform/CI --repo tools --repo deploy:write\n" +
				"    avr group grant add Platform --all-vms read --all-firewall-rules --yes\n" +
				"\n" +
				jsonFieldsHelp(groupGrantResultFields),
			Short:      "Grant a group access to resources.",
			Parameters: groupParameters(append(groupGrantParameters("add"), groupYesOption("Change grants without asking."))...),
		}
	case "avr group grant remove":
		return docgen.Description{
			Help: "Remove a group's grants.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Name each object as `avr group grant add` does, without a level. A\n" +
				"type-wide option removes the grant on every object of the type and\n" +
				"leaves the grants on single objects. A grant on an object that is gone\n" +
				"is removed by the object's ID, which `avr group grant list` shows.\n" +
				"\n" +
				"Lists the grants and asks first unless --yes is passed. The command\n" +
				"removes them in one change and reports each one's result. Removing a\n" +
				"grant the group does not hold counts as done; its members may still\n" +
				"have the access through a type-wide grant or a parent group.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group grant remove Platform/CI --repo tools\n" +
				"    avr group grant remove Platform --all-vms --yes\n" +
				"\n" +
				jsonFieldsHelp(groupGrantResultFields),
			Short:      "Remove a group's grants.",
			Parameters: groupParameters(append(groupGrantParameters("remove"), groupYesOption("Remove without asking."))...),
		}
	case "avr group limit":
		return docgen.Description{
			Help: "Show, set and clear a group's vCPU limit.\n" +
				"\n" +
				"A group's vCPU limit caps the vCPU that the group and its subgroups use\n" +
				"at once. Limits on parent groups apply too: a job starts only when it\n" +
				"fits under every limit on its group's path, counting what the other\n" +
				"groups below each one already use.\n",
			Short:    "Show, set and clear a group's vCPU limit.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "clear", Description: "Remove a group's own vCPU limit.", AutoShort: true},
				{Name: "list", Description: "Show the limits that apply to a group, its own and inherited.", AutoShort: true},
				{Name: "set", Description: "Set a group's own vCPU limit.", AutoShort: true},
			},
		}
	case "avr group limit list":
		return docgen.Description{
			Help: "Show the limits that apply to a group, its own and inherited.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group limit list Platform/CI\n" +
				"\n" +
				jsonFieldsHelp(groupLimitFields),
			Short:      "Show the limits that apply to a group, its own and inherited.",
			Parameters: groupParameters(),
		}
	case "avr group limit set":
		return docgen.Description{
			Help: "Set a group's own vCPU limit.\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				"Asks first unless --yes is passed or the change raises or keeps the\n" +
				"group's own limit: a first limit or a lower one can make new jobs wait.\n" +
				"Running jobs keep running.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group limit set Platform/CI --max-vcpu 64\n" +
				"\n" +
				jsonFieldsHelp(groupLimitSetFields),
			Short: "Set a group's own vCPU limit.",
			Parameters: groupParameters(
				docgen.Parameter{Param: docgen.Param{Name: "max_vcpu", Kind: "option", Opts: []string{"--max-vcpu"}, Type: "integer", Nargs: 1, Required: true, Help: descriptionText("The most vCPU the group and its subgroups may use at once.")}, CompletionKind: "Int"},
				groupYesOption("Set the limit without asking."),
			),
		}
	case "avr group limit clear":
		return docgen.Description{
			Help: "Remove a group's own vCPU limit.\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				"Asks first unless --yes is passed. Limits on parent groups still apply.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group limit clear Platform/CI --yes\n" +
				"\n" +
				jsonFieldsHelp(groupLimitClearFields),
			Short: "Remove a group's own vCPU limit.",
			Parameters: groupParameters(
				groupYesOption("Clear without asking."),
			),
		}
	case "avr group usage":
		return docgen.Description{
			Help: "Show the vCPU a group uses and the limits on its path.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Usage counts the group and its subgroups.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group usage Platform\n" +
				"    avr group usage Platform --json used_vcpu,pools\n" +
				"\n" +
				jsonFieldsHelp(groupUsageFields),
			Short:      "Show the vCPU a group uses and the limits on its path.",
			Parameters: groupParameters(),
		}
	case "avr group suspend":
		return docgen.Description{
			Help: "Suspend a group and the groups below it.\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				"While a group is suspended, new work in it and in the groups below it\n" +
				"is blocked, and so are management changes there. Running jobs finish.\n" +
				"The authority to suspend or resume a group comes from the groups above\n" +
				"it, and the root group cannot be suspended.\n" +
				"\n" +
				"Asks first unless --yes is passed. Suspending a suspended group replaces\n" +
				"its reason, or clears the reason when --reason is not given; the\n" +
				"question and the result say which, and a group already suspended with\n" +
				"the same reason counts as done.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group suspend Platform/CI --reason 'cost review'\n" +
				"    avr group suspend grp-0123456789abcdef0123456789abcdef --yes\n" +
				"\n" +
				jsonFieldsHelp(groupSuspendFields),
			Short: "Suspend a group and the groups below it.",
			Parameters: groupParameters(
				groupTextOption("reason", "TEXT", "Why the group is suspended, shown to those who may lift it."),
				groupYesOption("Suspend without asking."),
			),
		}
	case "avr group resume":
		return docgen.Description{
			Help: "Lift a group's suspension.\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				"Reads the group first: a group that is not suspended is left alone and\n" +
				"counts as done. Otherwise asks first unless --yes is passed. Resuming\n" +
				"lifts the group's own suspension; a suspended group above it still\n" +
				"applies. `avr group admin list` shows who can lift a suspension.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group resume Platform/CI\n" +
				"    avr group resume grp-0123456789abcdef0123456789abcdef --yes\n" +
				"\n" +
				jsonFieldsHelp(groupResumeFields),
			Short: "Lift a group's suspension.",
			Parameters: groupParameters(
				groupYesOption("Resume without asking."),
			),
		}
	case "avr group suspension":
		return docgen.Description{
			Help: "List, add and clear member suspensions in a group.\n" +
				"\n" +
				"A member suspended in a group cannot start new work or make management\n" +
				"changes in it or in the groups below it until the suspension is\n" +
				"cleared. Running jobs finish.\n" +
				"\n" +
				orgMemberNaming +
				"\n" +
				"`avr group suspension list` shows the user IDs of suspended members.\n" +
				"You cannot suspend yourself or clear your own suspension.\n",
			Short:    "List, add and clear member suspensions in a group.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "add", Description: "Suspend a member in a group and the groups below it.", AutoShort: true},
				{Name: "clear", Description: "Clear a member's suspension in a group.", AutoShort: true},
				{Name: "list", Description: "List the members suspended in a group.", AutoShort: true},
			},
		}
	case "avr group suspension list":
		return docgen.Description{
			Help: "List the members suspended in a group.\n" +
				"\n" +
				groupNaming +
				"\n" +
				"Lists the suspensions placed in this group, newest first. Suspensions\n" +
				"placed in a group above it apply here too and are listed with that\n" +
				"group.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group suspension list Platform/CI\n" +
				"    avr group suspension list Platform/CI --json user_id,reason\n" +
				"\n" +
				jsonFieldsHelp(groupSuspensionFields),
			Short: "List the members suspended in a group.",
			Parameters: groupParameters(
				docgen.Parameter{Param: docgen.Param{Name: "limit", Kind: "option", Opts: []string{"-L", "--limit"}, Type: "integer range", Nargs: 1, Help: descriptionText("Max suspensions to return."), ShowDefault: true, Default: 100}, Suffix: "  [default: 100; x>=1]", CompletionKind: "IntRange"},
			),
		}
	case "avr group suspension add":
		return docgen.Description{
			Help: "Suspend a member in a group and the groups below it.\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				orgMemberNaming +
				"\n" +
				"Asks first unless --yes is passed. You cannot suspend yourself. Only\n" +
				"an organization administrator can suspend another one, and a group\n" +
				"administrator cannot suspend someone whose authority over the group\n" +
				"comes from a group above their own.\n" +
				"\n" +
				"Suspending a member already suspended in the group counts as done; the\n" +
				"suspension then takes the reason given, or none when --reason is not\n" +
				"given, and the result says the member was already suspended.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group suspension add Platform/CI ada@example.com --reason 'leaked token'\n" +
				"    avr group suspension add Platform/CI usr-0123456789abcdef0123456789abcdef --yes\n" +
				"\n" +
				jsonFieldsHelp(groupSuspensionAddFields),
			Short: "Suspend a member in a group and the groups below it.",
			Parameters: groupParameters(
				groupTextOption("reason", "TEXT", "Why the member is suspended, shown to those who may clear it."),
				groupYesOption("Suspend without asking."),
			),
		}
	case "avr group suspension clear":
		return docgen.Description{
			Help: "Clear a member's suspension in a group.\n" +
				"\n" +
				groupNaming +
				"\n" +
				groupNamed +
				"\n" +
				orgMemberNaming +
				"\n" +
				"Reads the group's suspensions first: a member who is not suspended in\n" +
				"the group is left alone and counts as done. Otherwise asks first\n" +
				"unless --yes is passed. You cannot clear your own suspension.\n" +
				"\n" +
				"\b\n" +
				"Examples:\n" +
				"    avr group suspension clear Platform/CI usr-0123456789abcdef0123456789abcdef\n" +
				"    avr group suspension clear Platform/CI ada@example.com --yes\n" +
				"\n" +
				jsonFieldsHelp(groupSuspensionClearFields),
			Short: "Clear a member's suspension in a group.",
			Parameters: groupParameters(
				groupYesOption("Clear without asking."),
			),
		}
	case "avr group":
		return docgen.Description{
			Help: "Build and manage the organization's group tree.\n" +
				"\n" +
				"Groups hold members, service tokens, vCPU limits and grants of access\n" +
				"to resources. Organization members manage them while signed in (avr\n" +
				"auth device-login or avr auth login); a personal access token or\n" +
				"service token cannot. What you may change depends on the groups you\n" +
				"administer: `avr org governance` shows it.\n",
			Short:    "Build and manage the organization's group tree.",
			Usage:    []string{"[OPTIONS]", "COMMAND [ARGS]..."},
			Sections: true,
			Commands: []docgen.HelpCommand{
				{Name: "admin", Description: "List, add and remove a group's administrators.", AutoShort: true},
				{Name: "create", Description: "Create a group below a parent group.", AutoShort: true},
				{Name: "delete", Description: "Delete an empty group.", AutoShort: true},
				{Name: "edit", Description: "Rename a group or change its label.", AutoShort: true},
				{Name: "grant", Description: "List, add and remove a group's resource grants.", AutoShort: true},
				{Name: "limit", Description: "Show, set and clear a group's vCPU limit.", AutoShort: true},
				{Name: "list", Description: "List the organization's groups by path.", AutoShort: true},
				{Name: "member", Description: "List, add and remove a group's members.", AutoShort: true},
				{Name: "resume", Description: "Lift a group's suspension.", AutoShort: true},
				{Name: "suspend", Description: "Suspend a group and the groups below it.", AutoShort: true},
				{Name: "suspension", Description: "List, add and clear member suspensions in a group.", AutoShort: true},
				{Name: "usage", Description: "Show the vCPU a group uses and the limits on its path.", AutoShort: true},
				{Name: "view", Description: "Show a group's details and path.", AutoShort: true},
			},
		}
	}
	return docgen.Description{}
}

// groupMemberOptions are the options of a change to a group's members or
// administrators; yes, when given, is the help of --yes.
func groupMemberOptions(yes string) []docgen.Parameter {
	options := []docgen.Parameter{{Param: docgen.Param{Name: "file", Kind: "option", Opts: []string{"--file"}, Type: "text", Nargs: 1, Help: descriptionText("Read members from a file, one per line; - reads standard input.")}, Label: "--file FILE", CompletionKind: "Path", FileOkay: true}}
	if yes != "" {
		options = append(options, groupYesOption(yes))
	}
	return options
}

// groupGrantParameters describes the grant options of `group grant` mode:
// list, add or remove.
func groupGrantParameters(mode string) []docgen.Parameter {
	var parameters []docgen.Parameter
	for _, t := range groupGrantTypes {
		_, noun := groupGrantNouns(t.kind)
		// The ID's shape as the other commands' options show it.
		named := "by name or ID (" + t.prefix + "xxx)"
		if t.kind == "customer_vm" || t.kind == "egress_firewall_rule" {
			named = "by ID (" + t.prefix + "xxx)"
		}
		object, every := "", ""
		switch mode {
		case "list":
			object = "List the grants that apply to one " + noun + ", " + named + "."
		case "add":
			object = "Grant access to one " + noun + ", " + named + ", at read or the level after a colon. Repeatable."
			switch {
			case t.levelRequired:
				object = "Grant access to one " + noun + ", " + named + ", at the level after a colon. Repeatable."
			case len(t.levels) == 1:
				object = "Grant " + t.levels[0] + " access to one " + noun + ", " + named + ". Repeatable."
			}
			every = "Grant access to every " + noun + ", including later ones, at this level."
			if t.levelless {
				every = "Grant read access to every " + noun + ", including later ones."
			}
		case "remove":
			object = "Remove the grant on one " + noun + ", " + named + ". Repeatable."
			every = "Remove the grant on every " + noun + "; grants on single ones stay."
		}
		opts := []string{"--" + t.flag}
		if t.flag == "repo" {
			opts = []string{"-R", "--repo"}
		}
		name := strings.ReplaceAll(t.flag, "-", "_")
		parameters = append(parameters, docgen.Parameter{Param: docgen.Param{Name: name, Kind: "option", Opts: opts, Type: "text", Multiple: mode != "list", Nargs: 1, Help: descriptionText(object)}, CompletionKind: "String"})
		all := docgen.Parameter{Param: docgen.Param{Name: strings.ReplaceAll(t.all, "-", "_"), Kind: "option", Opts: []string{"--" + t.all}, Type: "boolean", Nargs: 1, IsFlag: true, Help: descriptionText(every)}, CompletionKind: "Bool"}
		switch {
		case mode == "list":
			continue
		case mode == "add" && !t.levelless:
			// The parser lowercases a level, so completion matches in any case.
			all.Type, all.IsFlag, all.Choices, all.CompletionKind = "choice", false, t.levels, "Choice"
		}
		parameters = append(parameters, all)
	}
	return parameters
}
