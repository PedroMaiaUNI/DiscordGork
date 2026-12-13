# 🤖 DiscordGork

> @gork isso eh verdade?

Bot paródia do Grok. O projeto usa o Discord API, uma cadeia de Markov e
integrações externas para gerar respostas e automatizar algumas tarefas. Tenha em mente que esse projeto foi feito apenas para entretenimento, e boa parte do código escrito teve auxílio de LLMs. Eu não tenho intenção de demonstrar minha habilidades com esse projeto, mas apenas manter ele como uma memória de uma piada engraçadinha que fiz com meus amigos no nosso servidor do Discord.

## Funcionalidades

### Comandos

O bot oferece os mesmos comandos por slash commands (`/`) e pelo prefixo
legado (`!`). Os slash commands são registrados automaticamente ao iniciar.

| Slash command | Comando legado | Descrição |
| --- | --- | --- |
| `/ping` | `!ping` | Verifica se o bot está online. |
| `/teste` | `!teste` | Executa o teste interno, disponível para usuários permitidos. |
| `/say mensagem` | `!say mensagem` | Envia uma mensagem pelo bot. |
| `/num` | `!num` | Mostra o contador de mensagens. |
| `/tabela` | `!tabela` | Envia o link da tabela. |
| `/addfrase frase` | `!addfrase frase` | Adiciona uma frase ao Gist. |
| `/rmfrase frase` | `!rmfrase frase` | Remove uma frase exata. |
| `/listfrases` | `!listfrases` | Lista as últimas 10 frases sem links. |
| `/listfrases filtro` | `!listfrases texto` | Busca uma frase ou informa uma quantidade. |
| `/listfrases autor` | `!listfrases @usuario` | Lista frases de um autor. |
| `/undo` | `!undo` | Restaura o último backup de frases. |
| `/markov` | `!markov` | Gera texto com a cadeia de Markov. |
| `/anime nome` | `!anime nome` | Busca um anime no AniList. |
| `/manga nome` | `!manga nome` | Busca um manga no AniList. |
| `/user nome` | `!user nome` | Busca um perfil de usuário no AniList. |
| `/im consulta` | `!im consulta` | Busca imagens com resultados navegáveis por botões. |
| `/inf probabilidade` | `!inf valor` | Altera a probabilidade, apenas para usuários permitidos. |
| `/attdata data` | `!attdata data` | Atualiza a data do midiacast, apenas para usuários permitidos. |

### Respostas e automações

- Responde automaticamente quando mencionado ou após atingir o limite de
  mensagens.
- Aprende com mensagens normais do servidor e gera texto com uma cadeia de
  Markov.
- Monitora palavras configuradas e mantém um contador de tempo desde a última
  ocorrência, incluindo recordes.
- Reage aleatoriamente com emojis da guilda configurada.
- Corrige embeds de links do X/Twitter, Instagram, Pixiv e Facebook.
- Detecta mensagens de voz `.ogg`, converte o áudio e envia a transcrição com
  `ffmpeg` e `whisper-cli`.
- Recebe imagens enviadas em mensagens privadas e agenda uma imagem diária.
- Responde a mensagens específicas, como perguntas sobre o midiacast.
- Aceita mensagens de webhooks configurados.

### Frases e armazenamento

- Carrega frases de um Gist secreto do GitHub.
- Adiciona, remove, lista e restaura frases.
- Mantém um backup local das frases.
- Atualiza o Gist de forma assíncrona após alterações.
- Desativa as funções de frases caso o Gist não seja carregado corretamente.

## Configuração

As configurações são carregadas do ambiente ou de um arquivo `.env`. Entre as
variáveis necessárias estão:

- `TOKEN`: token do bot Discord.
- `PERMITIDOS`: IDs dos usuários com acesso aos comandos administrativos.
- `SERVERS_PERMITIDOS`: IDs das guildas permitidas.
- `WEBHOOKS_BRIDGE`: IDs dos webhooks aceitos.
- `PALAVRA_MONITORADA`: palavras separadas por vírgula.
- `TONGA`: ID da guilda usada para carregar emojis.
- `GIST_ID`, `GIST_FILENAME` e `GITHUB_TOKEN`: acesso ao Gist.
- `SERPER_API_KEY`: chave usada na busca de imagens.
- `CARGO_CSGO`: ID do cargo que ativa uma resposta específica.

Para transcrever áudio, o ambiente também precisa disponibilizar `ffmpeg`,
`whisper-cli` e o modelo `models/ggml-small.bin`.


