package defaults

import (
	"strconv"
	"strings"

	"github.com/scaxe/scaxe-go/pkg/command"
)

type WhitelistCommand struct {
	command.BaseCommand
	server ServerInterface
}

func NewWhitelistCommand(server ServerInterface) *WhitelistCommand {
	return &WhitelistCommand{
		BaseCommand: command.BaseCommand{
			Name:        "whitelist",
			Description: "Manages the server whitelist",
			Usage:       "/whitelist <on|off|add|remove|list|reload> [player]",
			Permission:  "pocketmine.command.whitelist",
		},
		server: server,
	}
}

func (c *WhitelistCommand) Execute(sender command.CommandSender, args []string) bool {
	if len(args) < 1 {
		sender.SendMessage("§cUsage: " + c.Usage)
		return false
	}

	switch strings.ToLower(args[0]) {
	case "on":
		if c.server.IsWhitelistEnabled() {
			sender.SendMessage("§eWhitelist is already enabled")
			return true
		}
		c.server.SetWhitelistEnabled(true)
		sender.SendMessage("§aWhitelist enabled")
	case "off":
		if !c.server.IsWhitelistEnabled() {
			sender.SendMessage("§eWhitelist is already disabled")
			return true
		}
		c.server.SetWhitelistEnabled(false)
		sender.SendMessage("§aWhitelist disabled")
	case "add":
		if len(args) < 2 {
			sender.SendMessage("§cUsage: /whitelist add <player>")
			return false
		}
		name := strings.TrimSpace(args[1])
		if c.server.AddToWhitelist(name) {
			sender.SendMessage("§aAdded " + name + " to whitelist")
		} else {
			sender.SendMessage("§e" + name + " is already whitelisted")
		}
	case "remove":
		if len(args) < 2 {
			sender.SendMessage("§cUsage: /whitelist remove <player>")
			return false
		}
		name := strings.TrimSpace(args[1])
		if c.server.RemoveFromWhitelist(name) {
			sender.SendMessage("§aRemoved " + name + " from whitelist")
		} else {
			sender.SendMessage("§e" + name + " is not on the whitelist")
		}
	case "list":
		names := c.server.ListWhitelist()
		if len(names) == 0 {
			sender.SendMessage("§eWhitelist is empty")
			return true
		}
		sender.SendMessage("§aWhitelist (" + strconv.Itoa(len(names)) + "): §f" + strings.Join(names, ", "))
	case "reload":
		if err := c.server.ReloadWhitelist(); err != nil {
			sender.SendMessage("§cFailed to reload whitelist: " + err.Error())
			return false
		}
		sender.SendMessage("§aWhitelist reloaded")
	default:
		sender.SendMessage("§cUnknown whitelist command: " + args[0])
		return false
	}

	return true
}
