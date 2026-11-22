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
	palavras		  []string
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

	s.ChannelMessageSendReply(m.ChannelID, "✅ Frase adicionada!", m.Reference())
}

func HandleListFrases(s *discordgo.Session, m *discordgo.MessageCreate) {
	frasesMu.RLock()
	defer frasesMu.RUnlock()

	if len(frasesCache) == 0 {
		s.ChannelMessageSendReply(
			m.ChannelID,
			"⚠️ Nenhuma frase cadastrada ainda.",
			m.Reference(),
		)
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
				s.ChannelMessageSendReply(
					m.ChannelID,
					fmt.Sprintf(
						"🧾 Frase encontrada:\n\"%s\"\n👤 Autor: %s",
						f.Texto,
						f.Autor,
					),
					m.Reference(),
				)
				return
			}
		}

		s.ChannelMessageSendReply(
			m.ChannelID,
			fmt.Sprintf(
				"❌ Nenhuma frase contendo \"%s\" foi encontrada.",
				termo,
			),
			m.Reference(),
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
			s.ChannelMessageSendReply(
				m.ChannelID,
				"❌ Não foi possível identificar o autor.",
				m.Reference(),
			)
			return
		}

		var frasesAutor []utils.Frase
		for _, f := range frasesCache {
			if f.Autor == autorFiltro {
				frasesAutor = append(frasesAutor, f)
			}
		}

		if len(frasesAutor) == 0 {
			s.ChannelMessageSendReply(
				m.ChannelID,
				fmt.Sprintf(
					"❌ Nenhuma frase encontrada para o autor %s",
					autorFiltro,
				),
				m.Reference(),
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

		s.ChannelMessageSendReply(
			m.ChannelID,
			fmt.Sprintf(
				"📚 **Frases de %s:**\n%s",
				autorFiltro,
				msg,
			),
			m.Reference(),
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
		s.ChannelMessageSendReply(
			m.ChannelID,
			"⚠️ Todas as frases são links e foram ocultadas da listagem.",
			m.Reference(),
		)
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
		s.ChannelMessageSendReply(
			m.ChannelID,
			"⚠️ Resultado muito longo. Tente um número menor (ex: `!listfrases 5`).",
			m.Reference(),
		)
		return
	}

	s.ChannelMessageSendReply(
		m.ChannelID,
		fmt.Sprintf(
			"📜 **Últimas %d frases (sem links):**\n%s",
			len(ultimas),
			msg,
		),
		m.Reference(),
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
			s.ChannelMessageSendReply(m.ChannelID, "✅ Frase removida.", m.Reference())
			return
		}
	}

	s.ChannelMessageSendReply(m.ChannelID, "❌ Frase não encontrada.", m.Reference())

}

func HandleMarkov(s *discordgo.Session, m *discordgo.MessageCreate) {
	texto := mc.Generate("", 30)

	if texto == "" {
		s.ChannelMessageSendReply(
			m.ChannelID,
			"⚠️ Ainda não tenho dados suficientes para gerar texto.",
			m.Reference(),
		)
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
		s.ChannelMessageSendReply(
			m.ChannelID,
			"❌ Nenhum backup encontrado para restaurar.",
			m.Reference(),
		)
		return
	}

	err = utils.Update_Gist(
		os.Getenv("GIST_ID"),
		os.Getenv("GIST_FILENAME"),
		os.Getenv("GITHUB_TOKEN"),
		frasesBackup,
	)
	if err != nil {
		s.ChannelMessageSendReply(
			m.ChannelID,
			"❌ Erro ao restaurar o backup.",
			m.Reference(),
		)
		return
	}
	frasesMu.Lock()
	frasesCache = frasesBackup
	frasesMu.Unlock()

	s.ChannelMessageSendReply(
		m.ChannelID,
		"♻️ Backup restaurado com sucesso!",
		m.Reference(),
	)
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

		s.ChannelMessageSendReply(
			m.ChannelID,
			fmt.Sprintf(`Primeira vez que falamos "%s".`, palavra),
			m.Reference(),
		)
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

	s.ChannelMessageSendReply(
		m.ChannelID,
		msg,
		m.Reference(),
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
	if err := dg.Open(); err != nil {
		log.Fatal(err)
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
