package main

import (
	"reflect"
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("PERMITIDOS", " user1, user2 ,,")
	t.Setenv("SERVERS_PERMITIDOS", "server1, server2")
	t.Setenv("WEBHOOKS_BRIDGE", "webhook1, webhook2")
	t.Setenv("PALAVRA_MONITORADA", "termo monitorado")
	t.Setenv("TONGA", "tonga-id")

	if err := loadConfig(); err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}

	if want := []string{"user1", "user2"}; !reflect.DeepEqual(permitidos, want) {
		t.Errorf("permitidos = %v, want %v", permitidos, want)
	}
	if want := map[string]bool{"server1": true, "server2": true}; !reflect.DeepEqual(Servers_permitidos, want) {
		t.Errorf("Servers_permitidos = %v, want %v", Servers_permitidos, want)
	}
	if want := []string{"webhook1", "webhook2"}; !reflect.DeepEqual(webhooks_bridge, want) {
		t.Errorf("webhooks_bridge = %v, want %v", webhooks_bridge, want)
	}
	if PALAVRA_MONITORADA != "termo monitorado" {
		t.Errorf("PALAVRA_MONITORADA = %q, want %q", PALAVRA_MONITORADA, "termo monitorado")
	}
	if Tonga != "tonga-id" {
		t.Errorf("Tonga = %q, want %q", Tonga, "tonga-id")
	}
}

func TestLoadConfigRejectsMissingRequiredValues(t *testing.T) {
	t.Setenv("PERMITIDOS", "")
	if err := loadConfig(); err == nil {
		t.Fatal("loadConfig() error = nil, want missing PERMITIDOS error")
	}
}

func TestSlashCommandsAreCoherent(t *testing.T) {
	commands := slashCommands()
	expected := []string{
		"ping", "teste", "say", "num", "tabela", "addfrase", "rmfrase",
		"listfrases", "undo", "markov", "anime", "manga", "user", "im",
		"inf", "attdata", "leite",
	}

	if len(commands) != len(expected) {
		t.Fatalf("slashCommands() returned %d commands, want %d", len(commands), len(expected))
	}

	seen := make(map[string]bool, len(commands))
	for i, command := range commands {
		if command.Name != expected[i] {
			t.Errorf("command[%d].Name = %q, want %q", i, command.Name, expected[i])
		}
		if command.Description == "" {
			t.Errorf("command %q has no description", command.Name)
		}
		if seen[command.Name] {
			t.Errorf("duplicate command %q", command.Name)
		}
		seen[command.Name] = true
	}

	required := map[string]string{
		"say": "mensagem", "addfrase": "frase", "rmfrase": "frase",
		"anime": "nome", "manga": "nome", "user": "nome",
		"im": "consulta", "inf": "probabilidade", "attdata": "data",
	}
	for name, optionName := range required {
		command := commandByName(commands, name)
		if command == nil {
			t.Errorf("missing command %q", name)
			continue
		}
		if len(command.Options) != 1 || command.Options[0].Name != optionName || !command.Options[0].Required {
			t.Errorf("command %q options = %#v, want required option %q", name, command.Options, optionName)
		}
	}
}

func commandByName(commands []*discordgo.ApplicationCommand, name string) *discordgo.ApplicationCommand {
	for _, command := range commands {
		if command.Name == name {
			return command
		}
	}
	return nil
}

func TestSlashCommandMessageMapsOptions(t *testing.T) {
	tests := []struct {
		name    string
		options []*discordgo.ApplicationCommandInteractionDataOption
		want    string
	}{
		{
			name: "say",
			options: []*discordgo.ApplicationCommandInteractionDataOption{
				{Name: "mensagem", Type: discordgo.ApplicationCommandOptionString, Value: "ola"},
			},
			want: "!say ola",
		},
		{
			name: "addfrase",
			options: []*discordgo.ApplicationCommandInteractionDataOption{
				{Name: "frase", Type: discordgo.ApplicationCommandOptionString, Value: "frase nova"},
			},
			want: "!addfrase frase nova",
		},
		{
			name: "inf",
			options: []*discordgo.ApplicationCommandInteractionDataOption{
				{Name: "probabilidade", Type: discordgo.ApplicationCommandOptionInteger, Value: float64(75)},
			},
			want: "!inf 75",
		},
		{
			name: "listfrases",
			options: []*discordgo.ApplicationCommandInteractionDataOption{
				{Name: "autor", Type: discordgo.ApplicationCommandOptionUser, Value: "user-id"},
			},
			want: "!listfrases <@user-id>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := &discordgo.InteractionCreate{
				Interaction: &discordgo.Interaction{
					Type:      discordgo.InteractionApplicationCommand,
					ChannelID: "channel",
					Data: discordgo.ApplicationCommandInteractionData{
						Name:    tt.name,
						Options: tt.options,
					},
				},
			}
			m := slashCommandMessage(nil, i)
			if m == nil {
				t.Fatal("slashCommandMessage() = nil")
			}
			if m.Content != tt.want {
				t.Errorf("Content = %q, want %q", m.Content, tt.want)
			}
		})
	}
}
