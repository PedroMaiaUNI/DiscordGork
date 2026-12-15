package main

import (
	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	//"enconding/json"
	//"http"
	// "io"
	"bot/markov"
	"bot/utils"
	"github.com/robfig/cron/v3"
	"sync"
	"sync/atomic"
	"time"
)

var (
	n_mensagens        int64 = 195
	permitidos         []string
	midiacast          string  = "NÃO TEREMOS MAIS MIDIACAST"
	inf                float64 = 0.99
	mc                 *markov.MarkovChain
	CSGO               string
	Emojis             []*discordgo.Emoji
	frasesCache        []utils.Frase
	frasesMu           sync.RWMutex
	Servers_permitidos map[string]bool
	gist_carregado     bool = true
	webhooks_bridge    []string
	PALAVRA_MONITORADA string
	palavras           []string
	Tonga              string
)

const (
	DND_PATH          = "do_not_disturb.json"
	WORD_COUNTER_PATH = "word_counter.json"
)

func guildCreate(s *discordgo.Session, g *discordgo.GuildCreate) {
	if g.Guild.Unavailable {
		return
	}

	if Servers_permitidos[g.Guild.ID] {
		return
	}

	channels, err := s.GuildChannels(g.Guild.ID)
	if err == nil {
		for _, ch := range channels {
			if ch.Type == discordgo.ChannelTypeGuildText {
				_, _ = s.ChannelMessageSend(
					ch.ID,
					"https://media.discordapp.net/attachments/490286224754475008/1209105780876247062/SPOILER_1708325187840346.gif",
				)
				break
			}
		}
	}

	_ = s.GuildLeave(g.Guild.ID)
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func slashCommands() []*discordgo.ApplicationCommand {
	requiredString := func(name, description string) *discordgo.ApplicationCommandOption {
		return &discordgo.ApplicationCommandOption{
			Type:        discordgo.ApplicationCommandOptionString,
			Name:        name,
			Description: description,
			Required:    true,
		}
	}

	return []*discordgo.ApplicationCommand{
		{Name: "ping", Description: "Verifica se o bot está online."},
		{Name: "teste", Description: "Executa o teste interno do bot."},
		{Name: "say", Description: "Envia uma mensagem.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("mensagem", "Mensagem a ser enviada."),
		}},
		{Name: "num", Description: "Mostra o contador de mensagens."},
		{Name: "tabela", Description: "Envia o link da tabela."},
		{Name: "addfrase", Description: "Adiciona uma frase.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("frase", "Texto da frase."),
		}},
		{Name: "rmfrase", Description: "Remove uma frase.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("frase", "Texto exato da frase."),
		}},
		{Name: "listfrases", Description: "Lista ou busca frases.", Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "filtro",
				Description: "Texto ou quantidade de frases.",
			},
			{
				Type:        discordgo.ApplicationCommandOptionUser,
				Name:        "autor",
				Description: "Autor das frases.",
			},
		}},
		{Name: "markov", Description: "Gera texto com a cadeia de Markov."},
		{Name: "anime", Description: "Busca um anime.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("nome", "Nome do anime."),
		}},
		{Name: "manga", Description: "Busca um manga.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("nome", "Nome do manga."),
		}},
		{Name: "user", Description: "Busca um perfil de usuário.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("nome", "Nome do usuário."),
		}},
		{Name: "im", Description: "Busca imagens.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("consulta", "Termo da busca."),
		}},
		{Name: "inf", Description: "Altera a probabilidade de resposta.", Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionInteger,
				Name:        "probabilidade",
				Description: "Novo valor inteiro.",
				Required:    true,
			},
		}},
		{Name: "attdata", Description: "Altera a data do midiacast.", Options: []*discordgo.ApplicationCommandOption{
			requiredString("data", "Nova data."),
		}},
		{Name: "avif2gif", Description: "Converte AV1 Image File Format para gif.", Options: []*discordgo.ApplicationCommandOption{
			{
				Type: discordgo.ApplicationCommandOptionAttachment,
				Name: "arquivo",
				Description: "arquivo .avif",
				Required: false,
			},

		}},
		{Name: "webm2mp4", Description: "converte um video .webm para .mp4", Options: []*discordgo.ApplicationCommandOption{
			{
				Type: discordgo.ApplicationCommandOptionAttachment,
				Name: "arquivo",
				Description: "arquivo .mp4",
				Required: false,
			},
		}},
		/* {Name: "ffmpeg", Description: "Executa um comando customizado do FFmpeg", Options: []*discordgo.ApplicationCommandOption{
			{
				Type: discordgo.ApplicationCommandOptionAttachment,
				Name: "arquivo",
				Description: "arquivo a ser manipulado",
				Required: true,
			},
			}}, */
	}
}

func commandReply(s *discordgo.Session, m *discordgo.MessageCreate, text string) {
	if m.ID == "" {
		if _, err := s.ChannelMessageSend(m.ChannelID, text); err != nil {
			log.Printf("erro ao enviar resposta do comando: %v", err)
		}
		return
	}
	if _, err := s.ChannelMessageSendReply(m.ChannelID, text, m.Reference()); err != nil {
		log.Printf("erro ao responder comando: %v", err)
	}
}

func slashCommandMessage(s *discordgo.Session, i *discordgo.InteractionCreate) *discordgo.MessageCreate {
	if i == nil || i.Interaction == nil || i.Type != discordgo.InteractionApplicationCommand {
		return nil
	}

	data := i.ApplicationCommandData()
	content := "!" + data.Name
	var mentions []*discordgo.User

	option := func(name string) *discordgo.ApplicationCommandInteractionDataOption {
		return data.GetOption(name)
	}

	switch data.Name {
	case "say":
		if o := option("mensagem"); o != nil {
			content += " " + o.StringValue()
		}
	case "addfrase", "rmfrase":
		if o := option("frase"); o != nil {
			content += " " + o.StringValue()
		}
	case "listfrases":
		if o := option("autor"); o != nil {
			user := o.UserValue(s)
			mentions = []*discordgo.User{user}
			content += " <@" + user.ID + ">"
		} else if o := option("filtro"); o != nil {
			content += " " + o.StringValue()
		}
	case "anime", "manga", "user":
		if o := option("nome"); o != nil {
			content += " " + o.StringValue()
		}
	case "im":
		if o := option("consulta"); o != nil {
			content += " " + o.StringValue()
		}
	case "inf":
		if o := option("probabilidade"); o != nil {
			content += " " + strconv.FormatInt(o.IntValue(), 10)
		}
	case "attdata":
		if o := option("data"); o != nil {
			content += " " + o.StringValue()
		}
	}

	author := i.User
	if i.Member != nil && i.Member.User != nil {
		author = i.Member.User
	}

	return &discordgo.MessageCreate{
		Message: &discordgo.Message{
			ChannelID: i.ChannelID,
			Content:   content,
			Author:    author,
			Mentions:  mentions,
		},
	}
}

func executeSlashCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	m := slashCommandMessage(s, i)
	if m == nil {
		return
	}

	switch i.ApplicationCommandData().Name {
	case "ping":
		commandReply(s, m, "pong 🏓")
		return
	case "teste":
		if slices.Contains(permitidos, m.Author.ID) {
			commandReply(s, m, "oiiii")
			return
		} else {
			commandReply(s, m, "Sem permissão.")
			return
		}
	case "say":
		msg := strings.TrimSpace(strings.TrimPrefix(m.Content, "!say "))
		if msg == "" || strings.Contains(msg, "@everyone") {
			commandReply(s, m, "Mensagem inválida")
			return
		}
		commandReply(s, m, msg)
		return
	case "num":
		commandReply(s, m, strconv.FormatInt(atomic.LoadInt64(&n_mensagens), 10))
		return
	case "tabela":
		commandReply(s, m, "https://cdn.discordapp.com/attachments/919309611885015140/1424473155061285025/image.png?ex=694a3fc1&is=6948ee41&hm=3fa4e96cce2b043b6f42e0fb5e7e405c191f6576c63773f8854d92a5838e908d&")
		return
	case "addfrase":
		if gist_carregado {
			handleAddFrase(s, m)
			return
		} else {
			commandReply(s, m, "Função de frases indisponível.")
			return
		}
	case "rmfrase":
		if gist_carregado {
			HandleRemoveFrase(s, m)
			return
		} else {
			commandReply(s, m, "Função de frases indisponível.")
			return
		}
	case "listfrases":
		if gist_carregado {
			HandleListFrases(s, m)
			return
		} else {
			commandReply(s, m, "Função de frases indisponível.")
			return
		}
	case "undo":
		if gist_carregado {
			HandleUndo(s, m)
			return
		} else {
			commandReply(s, m, "Função de frases indisponível.")
			return
		}
	case "markov":
		HandleMarkov(s, m)
		return
	case "anime":
		termo := strings.TrimSpace(strings.TrimPrefix(m.Content, "!anime "))
		title, link, err := utils.SearchMedia("ANIME", termo)
		if err != nil {
			commandReply(s, m, "Erro: "+err.Error())
			return
		}
		commandReply(s, m, fmt.Sprintf("**%s**: %s", title, link))
		return
	case "manga":
		termo := strings.TrimSpace(strings.TrimPrefix(m.Content, "!manga "))
		title, link, err := utils.SearchMedia("MANGA", termo)
		if err != nil {
			commandReply(s, m, "Erro: "+err.Error())
			return
		}
		commandReply(s, m, fmt.Sprintf("**%s**: %s", title, link))
		return
	case "user":
		name := strings.TrimSpace(strings.TrimPrefix(m.Content, "!user "))
		user, err := utils.GetUserProfile(name)
		if err != nil {
			commandReply(s, m, "Erro: "+err.Error())
			return
		}
		embed := &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("Perfil de %s", user.Name),
			URL:         user.SiteUrl,
			Description: user.About,
			Color:       0x2E51A2,
			Thumbnail: &discordgo.MessageEmbedThumbnail{
				URL: user.Avatar.Large,
			},
		}
		if _, err := s.ChannelMessageSendEmbed(m.ChannelID, embed); err != nil {
			log.Printf("erro ao enviar perfil: %v", err)
		}
		return
	case "im":
		query := strings.TrimSpace(strings.TrimPrefix(m.Content, "!im "))
		utils.HandleSearchCommand(s, m, query, os.Getenv("SERPER_API_KEY"))
		return
	case "inf":
		if !slices.Contains(permitidos, m.Author.ID) {
			commandReply(s, m, "Sem permissão.")
			return
		}
		value := strings.TrimSpace(strings.TrimPrefix(m.Content, "!inf "))
		if value == "" || !isNumber(value) {
			commandReply(s, m, "Mensagem inválida")
			return
		}
		inf, _ = strconv.ParseFloat(value, 64)
		commandReply(s, m, "Probabilidade alterada.")
		return
	case "attdata":
		if !slices.Contains(permitidos, m.Author.ID) {
			commandReply(s, m, "Sem permissão.")
			return
		}
		midiacast = strings.TrimSpace(strings.TrimPrefix(m.Content, "!attdata "))
		commandReply(s, m, "data alterada para "+midiacast)
		return
	case "leite":
		commandReply(s, m, `**LEITE
ingredientes
meu pau

ferramentas
sua mão

instruções
1. bate uma pra mim**`)
		return
	case "avif2gif":
		utils.HandleAvif2Gif(s,i)
		return
	case "webm2mp4":
		utils.HandleWebm2Mp4(s,i)
		return
	}
}

func slashCommandHandler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i == nil || i.Interaction == nil || i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	})
	if err != nil {
		log.Printf("erro ao confirmar slash command: %v", err)
		return
	}

	executeSlashCommand(s, i)

	content := "Comando executado."
	if _, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	}); err != nil {
		log.Printf("erro ao atualizar resposta do slash command: %v", err)
	}
}

func registerSlashCommands(s *discordgo.Session) error {
	if s.State.Application == nil || s.State.Application.ID == "" {
		return fmt.Errorf("application ID indisponível")
	}
	_, err := s.ApplicationCommandBulkOverwrite(
		s.State.Application.ID,
		"",
		slashCommands(),
	)
	return err
}

func iniciarAgendador(s *discordgo.Session) {

	loc, _ := time.LoadLocation("America/Sao_Paulo")
	c := cron.New(cron.WithLocation(loc))

	_, err := c.AddFunc("0 13 * * *", func() {
		utils.Load_ImgSexta(s)
	})

	if err != nil {
		return
	}

	c.Start()
}

func handleAddFrase(s *discordgo.Session, m *discordgo.MessageCreate) {
	msg := strings.TrimSpace(strings.TrimPrefix(m.Content, "!addfrase"))
	if msg == "" || strings.Contains(msg, "@everyone") {
		return
	}

	frasesMu.Lock()
	frasesCache = append(frasesCache, utils.Frase{
		Texto: msg,
		Autor: m.Author.Username,
	})
	utils.BackupFrases(frasesCache)
	frasesMu.Unlock()

	saveFrasesAsync()

	commandReply(s, m, "✅ Frase adicionada!")
}

func HandleListFrases(s *discordgo.Session, m *discordgo.MessageCreate) {
	frasesMu.RLock()
	defer frasesMu.RUnlock()

	if len(frasesCache) == 0 {
		commandReply(s, m, "⚠️ Nenhuma frase cadastrada ainda.")
		return
	}

	// args / termo
	args := strings.Fields(m.Content)
	termo := ""
	if len(args) > 1 {
		termo = strings.Join(args[1:], " ")
	}
	termo = strings.TrimSpace(termo)

	// 🔍 Busca por texto (não número, não autor, não menção)
	if termo != "" &&
		!isNumber(termo) &&
		!strings.Contains(termo, "#") &&
		!strings.HasPrefix(termo, "<@") {

		for _, f := range frasesCache {
			if strings.Contains(
				strings.ToLower(f.Texto),
				strings.ToLower(termo),
			) {
				commandReply(
					s,
					m,
					fmt.Sprintf(
						"🧾 Frase encontrada:\n\"%s\"\n👤 Autor: %s",
						f.Texto,
						f.Autor,
					),
				)
				return
			}
		}

		commandReply(
			s,
			m,
			fmt.Sprintf(
				"❌ Nenhuma frase contendo \"%s\" foi encontrada.",
				termo,
			),
		)
		return
	}

	// 👤 Filtro por autor (# ou <@>)
	if strings.Contains(termo, "#") || strings.HasPrefix(termo, "<@") {
		autorFiltro := termo

		// menção <@>
		if strings.HasPrefix(termo, "<@") && len(m.Mentions) > 0 {
			autorFiltro = m.Mentions[0].Username
		}

		if autorFiltro == "" {
			commandReply(s, m, "❌ Não foi possível identificar o autor.")
			return
		}

		var frasesAutor []utils.Frase
		for _, f := range frasesCache {
			if f.Autor == autorFiltro {
				frasesAutor = append(frasesAutor, f)
			}
		}

		if len(frasesAutor) == 0 {
			commandReply(
				s,
				m,
				fmt.Sprintf(
					"❌ Nenhuma frase encontrada para o autor %s",
					autorFiltro,
				),
			)
			return
		}

		var b strings.Builder
		for i, f := range frasesAutor {
			fmt.Fprintf(&b, "%d. %s\n", i+1, f.Texto)
		}

		msg := b.String()
		if len(msg) > 1900 {
			msg = msg[:1900]
		}

		commandReply(
			s,
			m,
			fmt.Sprintf(
				"📚 **Frases de %s:**\n%s",
				autorFiltro,
				msg,
			),
		)
		return
	}

	// 🔢 Quantidade
	quantidade := 10
	if isNumber(termo) {
		q, _ := strconv.Atoi(termo)
		if q > 0 {
			quantidade = q
		}
	}

	// 🚫 Remove links
	var semLinks []utils.Frase
	for _, f := range frasesCache {
		if !strings.HasPrefix(strings.ToLower(f.Texto), "http://") &&
			!strings.HasPrefix(strings.ToLower(f.Texto), "https://") {
			semLinks = append(semLinks, f)
		}
	}

	if len(semLinks) == 0 {
		commandReply(s, m, "⚠️ Todas as frases são links e foram ocultadas da listagem.")
		return
	}

	if quantidade > len(semLinks) {
		quantidade = len(semLinks)
	}

	ultimas := semLinks[len(semLinks)-quantidade:]

	var b strings.Builder
	offset := len(semLinks) - len(ultimas)
	for i, f := range ultimas {
		fmt.Fprintf(
			&b,
			"%d. %s (por %s)\n",
			offset+i+1,
			f.Texto,
			f.Autor,
		)
	}

	msg := b.String()
	if len(msg) > 1900 {
		commandReply(s, m, "⚠️ Resultado muito longo. Tente um número menor (ex: `!listfrases 5`).")
		return
	}

	commandReply(
		s,
		m,
		fmt.Sprintf(
			"📜 **Últimas %d frases (sem links):**\n%s",
			len(ultimas),
			msg,
		),
	)

}

func saveFrasesAsync() {
	go func() {
		frasesMu.RLock()
		defer frasesMu.RUnlock()

		_ = utils.Update_Gist(
			os.Getenv("GIST_ID"),
			os.Getenv("GIST_FILENAME"),
			os.Getenv("GITHUB_TOKEN"),
			frasesCache,
		)
	}()
}

func HandleRemoveFrase(s *discordgo.Session, m *discordgo.MessageCreate) {
	alvo := strings.TrimSpace(strings.TrimPrefix(m.Content, "!rmfrase"))

	frasesMu.Lock()
	defer frasesMu.Unlock()

	for i, f := range frasesCache {
		if f.Texto == alvo {
			frasesCache = append(frasesCache[:i], frasesCache[i+1:]...)
			utils.BackupFrases(frasesCache)
			saveFrasesAsync()
			commandReply(s, m, "✅ Frase removida.")
			return
		}
	}

	commandReply(s, m, "❌ Frase não encontrada.")

}

func HandleMarkov(s *discordgo.Session, m *discordgo.MessageCreate) {
	texto := mc.Generate("", 30)

	if texto == "" {
		commandReply(s, m, "⚠️ Ainda não tenho dados suficientes para gerar texto.")
		return
	}

	s.ChannelMessageSend(m.ChannelID, texto)
}

func HandleAutoMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	frasesMu.RLock()
	defer frasesMu.RUnlock()

	if len(frasesCache) > 0 && rand.Intn(2) == 0 {
		f := frasesCache[rand.Intn(len(frasesCache))]
		s.ChannelMessageSend(m.ChannelID, f.Texto)
		return
	}

	s.ChannelMessageSend(m.ChannelID, mc.Generate("", 30))
}

func HandleUndo(s *discordgo.Session, m *discordgo.MessageCreate) {
	frasesBackup, err := utils.LoadLastBackup()
	if err != nil {
		commandReply(s, m, "❌ Nenhum backup encontrado para restaurar.")
		return
	}

	err = utils.Update_Gist(
		os.Getenv("GIST_ID"),
		os.Getenv("GIST_FILENAME"),
		os.Getenv("GITHUB_TOKEN"),
		frasesBackup,
	)
	if err != nil {
		commandReply(s, m, "❌ Erro ao restaurar o backup.")
		return
	}
	frasesMu.Lock()
	frasesCache = frasesBackup
	frasesMu.Unlock()

	commandReply(s, m, "♻️ Backup restaurado com sucesso!")
}

func HandlePalavraMonitorada(s *discordgo.Session, m *discordgo.MessageCreate, palavras []string) {
	content := strings.ToLower(m.Content)

	for _, palavra := range palavras {
		palavra = strings.ToLower(palavra)
		if strings.Contains(content, palavra) {
			HandlePalavra(s, m, palavra)
			return
		}
	}
}

func HandlePalavra(s *discordgo.Session, m *discordgo.MessageCreate, palavra string) {
	counter, err := utils.Load_WordCounter(WORD_COUNTER_PATH)
	if err != nil {
		log.Println("load word counter:", err)
		return
	}

	nowMs := time.Now().UnixMilli()

	stat, exists := counter[palavra]

	// PRIMEIRA VEZ
	if !exists {
		counter[palavra] = utils.WordStat{
			Last:       nowMs,
			Record:     0,
			RecordDate: 0,
		}

		_ = utils.Save_WordCounter(WORD_COUNTER_PATH, counter)

		commandReply(s, m, fmt.Sprintf(`Primeira vez que falamos "%s".`, palavra))
		return
	}

	// diferença em SEGUNDOS
	diffSeconds := (nowMs - stat.Last) / 1000

	tempoAtual := utils.FormatDuration(diffSeconds)
	tempoRecorde := utils.FormatDuration(stat.Record)

	msg := fmt.Sprintf(
		"Estamos há %s sem falar \"%s\".\nNosso recorde atual é de %s.",
		tempoAtual,
		palavra,
		tempoRecorde,
	)

	// NOVO RECORDE
	if diffSeconds > stat.Record {
		stat.Record = diffSeconds
		stat.RecordDate = nowMs
		msg += "\n🎉 **Novo recorde!**"
	}

	// atualiza última ocorrência
	stat.Last = nowMs
	counter[palavra] = stat

	_ = utils.Save_WordCounter(WORD_COUNTER_PATH, counter)

	commandReply(
		s,
		m,
		msg,
	)
}

func requiredEnv(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s ausente ou vazio", key)
	}
	return value, nil
}

func envList(key string) ([]string, error) {
	value, err := requiredEnv(key)
	if err != nil {
		return nil, err
	}

	items := strings.Split(value, ",")
	result := make([]string, 0, len(items))
	for _, item := range items {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%s não contém nenhum valor", key)
	}
	return result, nil
}

func loadConfig() error {
	var err error
	if permitidos, err = envList("PERMITIDOS"); err != nil {
		return err
	}

	servers, err := envList("SERVERS_PERMITIDOS")
	if err != nil {
		return err
	}
	Servers_permitidos = make(map[string]bool, len(servers))
	for _, id := range servers {
		Servers_permitidos[id] = true
	}

	if webhooks_bridge, err = envList("WEBHOOKS_BRIDGE"); err != nil {
		return err
	}
	if PALAVRA_MONITORADA, err = requiredEnv("PALAVRA_MONITORADA"); err != nil {
		return err
	}
	palavras = strings.Split(PALAVRA_MONITORADA, ", ")
	if Tonga, err = requiredEnv("TONGA"); err != nil {
		return err
	}
	return nil
}

func main() {
	_ = godotenv.Load()

	if err := loadConfig(); err != nil {
		log.Fatal("Erro na configuração: ", err)
	}

	token := os.Getenv("TOKEN")
	CSGO = os.Getenv("CARGO_CSGO")
	if token == "" {
		log.Fatal("TOKEN ausente")
	}

	// 🔹 Load inicial do Gist (UMA VEZ)
	frases, err := utils.Load_Gist(
		os.Getenv("GIST_ID"),
		os.Getenv("GIST_FILENAME"),
		os.Getenv("GITHUB_TOKEN"),
	)
	if err != nil {
		log.Print("Erro ao carregar Gist. Funções de frases serão desabilitadas até prox. boot.\n", err)
		gist_carregado = false
	}
	frasesCache = frases
	fmt.Println("Frases carregadas:", len(frasesCache))

	// 🔹 Markov
	mc, err = markov.NewMarkovChain("markov_chain.json")
	if err != nil {
		log.Fatal(err)
	}

	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatal(err)
	}

	Emojis, _ = dg.GuildEmojis(Tonga)
	Emojis = append(Emojis, &discordgo.Emoji{Name: "🫃"})

	dg.AddHandler(messageCreate)
	dg.AddHandler(guildCreate)
	dg.AddHandler(utils.InteractionHandler)
	dg.AddHandler(slashCommandHandler)
	if err := dg.Open(); err != nil {
		log.Fatal(err)
	}
	if err := registerSlashCommands(dg); err != nil {
		log.Fatal("Erro ao registrar slash commands: ", err)
	}

	fmt.Println("Bot online 🚀")
	go iniciarAgendador(dg)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	dg.Close()
}

func bot_mencionado(s *discordgo.Session, m *discordgo.MessageCreate) bool {

	bot_id := s.State.User.ID

	loop := func(m []*discordgo.User, id string) bool {
		for _, user := range m {
			if user.ID == id {
				return true
			}
		}
		return false
	}

	mentioned := loop(m.Mentions, bot_id)
	return mentioned
}

func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.Bot {
		// return
		valid := false
		for _, wid := range webhooks_bridge {
			if wid == m.Author.ID {
				valid = true
			}
		}

		if !valid {
			return
		}
	}
	HandlePalavraMonitorada(s, m, palavras)
	utils.MaybeReact(s, m, Emojis)
	utils.HandleFixEmbeds(s, m)
	utils.Handler_ImgSexta(s, m)
	for _, att := range m.Attachments {
		if strings.HasSuffix(att.Filename, ".ogg") && att.Waveform != "" {

			s.ChannelMessageSend(m.ChannelID, "🎙️ Mensagem de voz detectada! Baixando em segundo plano...")

			go func(sess *discordgo.Session, url, filename, channelID, messageID string) {
				pastaDestino := "audios"
				err := os.MkdirAll(pastaDestino, os.ModePerm)
				if err != nil {
					sess.ChannelMessageSend(channelID, "❌ Erro ao criar pasta de áudios.")
					return
				}

				// monta o caminho completo do arquivo
				nomeArquivo := fmt.Sprintf("%s_%s", messageID, filename)
				caminhoCompleto := filepath.Join(pastaDestino, nomeArquivo)

				// Chama a função passando a url e o caminho do arquivo
				erro := utils.Baixar_audio(url, caminhoCompleto)
				if erro != nil {
					sess.ChannelMessageSend(channelID, "❌ Erro ao baixar o áudio: "+erro.Error())
					return
				}

				sess.ChannelMessageSend(channelID, "✍️ Transcrevendo áudio...")

				texto, err := utils.Transcrever(caminhoCompleto)
				if err != nil {
					sess.ChannelMessageSend(channelID, "❌ Erro na transcrição: "+err.Error())
					return
				}
				if len(texto) > 1900 {
					texto = texto[:1900] + "... mucho testo (limite de tamanho)"
				}

				// Envia o texto no canal
				mensagemResposta := fmt.Sprintf("🗣️ **Transcrição:**\n> %s", texto)
				sess.ChannelMessageSend(channelID, mensagemResposta)
			}(s, att.URL, att.Filename, m.ChannelID, m.ID)
		}
	}

	if m.Author.ID == "271218339311910912" && strings.Contains(m.Content, "mygo") {
		s.MessageReactionAdd(m.ChannelID, m.Reference().MessageID, "🧩")
		s.MessageReactionAdd(m.ChannelID, m.Reference().MessageID, "🦖")
		//return
	}
	if slices.Contains(m.MentionRoles, CSGO) {
		s.ChannelMessageSendReply(
			m.ChannelID,
			"OXALAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA \nhttps://cdn.discordapp.com/attachments/1362454934997696642/1450575623914524702/ezgif-6-96d301a97c.gif?ex=69503853&is=694ee6d3&hm=06c1b8ddb2bd15206188ced55cf404b74d68b881d18b03e7aa7993951b169ca0&",
			m.Reference(),
		)
		//return
	}

	if !strings.HasPrefix(m.Content, "!") {
		_ = mc.AddMessage(m.Content)
		//return
	}

	if atomic.AddInt64(&n_mensagens, 1) >= 200 || bot_mencionado(s, m) {
		HandleAutoMessage(s, m)
		atomic.StoreInt64(&n_mensagens, 0)
	}

	if m.Content == "!ping" {
		s.ChannelMessageSend(m.ChannelID, "pong 🏓")
		return
	}

	if m.Content == "!teste" {
		if slices.Contains(permitidos, m.Author.ID) {
			s.ChannelMessageSendReply(m.ChannelID, "oiiii", m.Reference())
		}
		return
	}

	if after, ok := strings.CutPrefix(m.Content, "!say "); ok {
		msg := after
		if msg == "" || strings.Contains(msg, "@everyone") {
			s.ChannelMessageSendReply(m.ChannelID, "Mensagem inválida", m.Reference())
			return
		}
		s.ChannelMessageSend(m.ChannelID, msg)
		return
	}

	if m.Content == "!num" {
		s.ChannelMessageSend(m.ChannelID, strconv.FormatInt(atomic.LoadInt64(&n_mensagens), 10))
		return
	}

	if m.Content == "!tabela" {
		s.ChannelMessageSend(m.ChannelID, "https://cdn.discordapp.com/attachments/919309611885015140/1424473155061285025/image.png?ex=694a3fc1&is=6948ee41&hm=3fa4e96cce2b043b6f42e0fb5e7e405c191f6576c63773f8854d92a5838e908d&")
	}

	switch {
	case strings.HasPrefix(m.Content, "!addfrase "):
		if gist_carregado {
			handleAddFrase(s, m)
		}
		return

	case strings.HasPrefix(m.Content, "!rmfrase "):
		if gist_carregado {
			HandleRemoveFrase(s, m)
		}
		return

	case strings.HasPrefix(m.Content, "!listfrases"):
		if gist_carregado {
			HandleListFrases(s, m)
		}
		return

	case m.Content == "!undo":
		if gist_carregado {
			HandleUndo(s, m)
		}
		return

	case m.Content == "!markov":
		HandleMarkov(s, m)
		return

	case strings.HasPrefix(m.Content, "!anime "):
		termo := strings.TrimSpace(m.Content[len("!anime "):])
		if termo == "" {
			s.ChannelMessageSendReply(m.ChannelID, "Use: !anime <nome>", m.Reference())
			return
		}
		title, link, err := utils.SearchMedia("ANIME", termo)
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Erro: "+err.Error())
			return
		}
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("**%s**: %s", title, link))
		return

	case strings.HasPrefix(m.Content, "!manga "):
		termo := strings.TrimSpace(m.Content[len("!manga "):])
		if termo == "" {
			s.ChannelMessageSendReply(m.ChannelID, "Use: !manga <nome>", m.Reference())
			return
		}
		title, link, err := utils.SearchMedia("MANGA", termo)
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Erro: "+err.Error())
			return
		}
		s.ChannelMessageSend(m.ChannelID, fmt.Sprintf("**%s**: %s", title, link))
		return

	case strings.HasPrefix(m.Content, "!user "):
		name := strings.TrimSpace(m.Content[len("!user "):])
		if name == "" {
			s.ChannelMessageSend(m.ChannelID, "Use: !user <nome>")
			return
		}
		user, err := utils.GetUserProfile(name)
		if err != nil {
			s.ChannelMessageSend(m.ChannelID, "Erro: "+err.Error())
			return
		}
		embed := &discordgo.MessageEmbed{
			Title:       fmt.Sprintf("Perfil de %s", user.Name),
			URL:         user.SiteUrl,
			Description: user.About,
			Color:       0x2E51A2,
			Thumbnail: &discordgo.MessageEmbedThumbnail{
				URL: user.Avatar.Large,
			},
		}
		s.ChannelMessageSendEmbed(m.ChannelID, embed)
	case strings.HasPrefix(m.Content, "!im"):
		query := strings.TrimSpace(m.Content[len("!im"):])
		if query == "" {
			s.ChannelMessageSend(m.ChannelID, "Use: !im <img>")
			return
		}
		utils.HandleSearchCommand(s, m, query, os.Getenv("SERPER_API_KEY"))
	}

	if strings.Contains(m.Content, "!inf ") {
		if slices.Contains(permitidos, m.Author.ID) {
			msg := strings.TrimPrefix(m.Content, "!inf ")
			if msg == "" || !isNumber(msg) {
				s.ChannelMessageSendReply(
					m.ChannelID,
					"Mensagem inválida",
					m.Reference(),
				)
				return
			}
			inf, _ = strconv.ParseFloat(msg, 64)
			s.ChannelMessageSendReply(
				m.ChannelID,
				"Probabilidade alterada.",
				m.Reference(),
			)
			return
		}

	}

	if strings.Contains(strings.ToLower(m.Content), "quando") &&
		strings.Contains(strings.ToLower(m.Content), "acaba") &&
		strings.Contains(strings.ToLower(m.Content), "midiacast") {
		s.ChannelMessageSendReply(m.ChannelID, midiacast, m.Reference())
		return
	}
	if strings.Contains(strings.ToLower(m.Content), "qual o minimo") || strings.Contains(strings.ToLower(m.Content), "qual o mínimo") {
		s.MessageReactionAdd(m.ChannelID, m.Reference().MessageID, "🫃")
	}
	if strings.Contains(m.Content, "!attdata ") {
		if slices.Contains(permitidos, m.Author.ID) {
			nova_data := strings.TrimPrefix(m.Content, "!attdata ")
			midiacast = nova_data
			s.ChannelMessageSendReply(m.ChannelID, "data alerada para "+nova_data, m.Reference())
			return
		}
	}
	if m.Content == "!leite" {
		s.ChannelMessageSend(m.ChannelID, `
			**LEITE
ingredientes
meu pau

ferramentas
sua mão

instruções
   	1. bate uma pra mim**`)
	}

	if strings.Contains(strings.ToLower(m.Content), "is this true") {
		r := rand.Float32() // número entre 0.0 e 1.0

		var resposta string

		switch {
		case r < 0.2:
			resposta = "https://tenor.com/view/morgan-freeman-true-morgan-freeman-true-nodding-gif-13973817878387504960"
		case r < 0.4:
			resposta = "https://tenor.com/view/anon-chihaya-chihaya-anon-anon-chihaya-mygo-gif-14775622618894457051"
		case r < 0.6:
			resposta = "https://tenor.com/view/its-peak-its-mid-fight-morgan-freeman-gif-6564041502742593422"
		case r < 0.8:
			resposta = "https://tenor.com/view/chihaya-anon-anon-chihaya-anon-true-mygo-true-gif-11063547078262177235"
		default:
			resposta = "https://cdn.discordapp.com/attachments/1362454934997696642/1374740964790243399/images373.jpg?ex=682f26cb&is=682dd54b&hm=b6230e85ddd3e2ce9eb9c2bfd8dbab0d3936cac158462cac60f06a9f7fe149ca&"

		}

		s.ChannelMessageSendReply(
			m.ChannelID,
			resposta,
			m.Reference(),
		)

		return
	}

}
