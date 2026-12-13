package defaults

import (
	"github.com/scaxe/scaxe-go/pkg/command"
)

type ResetPasswordCommand struct {
	command.BaseCommand
	server ServerInterface
}

func NewResetPasswordCommand(server ServerInterface) *ResetPasswordCommand {
	return &ResetPasswordCommand{
		BaseCommand: command.BaseCommand{
			Name:        "resetpassword",
			Description: "Removes a player's login password so they can register again",
			Usage:       "/resetpassword <player>",
			Permission:  "pocketmine.command.op",
		},
		server: server,
	}
}

func (c *ResetPasswordCommand) Execute(sender command.CommandSender, args []string) bool {
	if len(args) < 1 {
		sender.SendMessage("§cUsage: " + c.Usage)
		return false
	}

	name := args[0]
	if c.server.ResetPassword(name) {
		sender.SendMessage("§aPassword of " + name + " has been reset. They must set a new password on next login.")
	} else {
		sender.SendMessage("§eNo password account found for " + name)
	}
	return true
}
