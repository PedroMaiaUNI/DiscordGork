package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func responderErro(s *discordgo.Session, i *discordgo.InteractionCreate, msg string) {
	s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &msg,
	})
}

func GetURL(s *discordgo.Session, i *discordgo.InteractionCreate, extension string) (string, string, error) {
	data := i.ApplicationCommandData()
	// ve se há anexo na msg
	if len(data.Options) > 0 && data.Resolved != nil && len(data.Resolved.Attachments) > 0 {
		attid := data.Options[0].Value.(string)
		if att, ok := data.Resolved.Attachments[attid]; ok {
			if strings.HasSuffix(strings.ToLower(att.Filename), extension) {
				return att.URL, att.Filename, nil
			}
			return "", "", fmt.Errorf("extensão inválida: %s", extension)
		}
	}
	//busca nas msg recentes
	msgs, err := s.ChannelMessages(i.ChannelID, 10, "", "", "")
	if err != nil {
		return "", "", fmt.Errorf("erro ao ler histórico do chat: %w", err)
	}
	for _, msg := range msgs {
		for _, att := range msg.Attachments {
			if strings.HasSuffix(strings.ToLower(att.Filename), extension) {
				return att.URL, att.Filename, nil
			}
		}
	}
	return "", "", fmt.Errorf("nenhum anexo encontrado nas ultimas 10 mensagens")
}

func Avif_to_Gif(path string) (string, error) {
	caminhoGif := strings.TrimSuffix(path, filepath.Ext(path)) + ".gif"
	//ffmpeg -i input.avif -filter_complex "[0:v:1]split[s0][s1];[s0]palettegen=stats_mode=diff[p];[s1][p]paletteuse=dither=bayer:bayer_scale=5:diff_mode=rectangle" -loop 0 output.gif
	filtro := `[0:v:1]split[s0][s1];[s0]palettegen=stats_mode=diff[p];[s1][p]paletteuse=dither=bayer:bayer_scale=5:diff_mode=rectangle`
	cmd := exec.Command(
		"ffmpeg",
		"-i", path,
		"-filter_complex", filtro,
		"-loop", "0",
		caminhoGif,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("erro no ffmpeg: %v - %s", err, string(out))
	}

	return caminhoGif, nil
}

func HandleAvif2Gif(s *discordgo.Session, i *discordgo.InteractionCreate) {

	// 2. Localiza a URL do AVIF
	url, filename, err := GetURL(s, i, ".avif")
	if err != nil {
		responderErro(s, i, "❌ "+err.Error())
		return
	}

	// 3. Baixa o arquivo AVIF
	os.MkdirAll("temp", os.ModePerm)
	caminhoAvif := filepath.Join("temp", fmt.Sprintf("%s_%s", i.ID, filename))
	defer os.Remove(caminhoAvif)

	if err := Baixar_audio(url, caminhoAvif); err != nil {
		responderErro(s, i, "❌ Erro ao baixar o arquivo: "+err.Error())
		return
	}

	// 4. Converte para GIF
	caminhoGif, err := Avif_to_Gif(caminhoAvif)
	if err != nil {
		responderErro(s, i, "❌ Erro na conversão: "+err.Error())
		return
	}
	defer os.Remove(caminhoGif)

	// 5. Abre o GIF gerado e envia como anexo na resposta do Slash Command
	arquivoGif, err := os.Open(caminhoGif)
	if err != nil {
		responderErro(s, i, "❌ Erro ao abrir GIF gerado.")
		return
	}
	defer arquivoGif.Close()

	nomeSaida := strings.TrimSuffix(filename, filepath.Ext(filename)) + ".gif"

	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Files: []*discordgo.File{
			{
				Name:        nomeSaida,
				ContentType: "image/gif",
				Reader:      arquivoGif,
			},
		},
	})
	if err != nil {
		responderErro(s, i, "❌ O GIF gerado ultrapassou o limite de tamanho de upload do Discord.")
	}
}

/* func ExecCustom(s *discordgo.Session, i *discordgo.InteractionCreate, str string) (string,error){
// params := strings.Split(s," ")
url, filename, err := GetURL()
if err != nil {
	return "", fmt.Errorf("erro ao obter o arquivo anexado: %s",err)
}

os.MkdirAll("temp", os.ModePerm)
caminhoAvif := filepath.Join("temp", fmt.Sprintf("%s_%s", i.ID, filename))
defer os.Remove(caminhoAvif)

if err := Baixar_audio(url, caminhoAvif); err != nil {
	return "",fmt.Errorf("❌ Erro ao baixar o arquivo: " + err.Error())

}

cmd := exec.Command(
	 "-i", filename,
	 str,
)
defer os.Remove()


if out,err := cmd.CombinedOutput(); err != nil{
	return "", fmt.Errorf("erro no ffmpeg: %v - %s", err, string(out))
}
} */

func Webm_to_Mp4(path string) (string, error) {
	caminhoMp4 := strings.TrimSuffix(path, filepath.Ext(path)) + ".mp4"
	cmd := exec.Command(
		"ffmpeg",
		"-y",
		"-i", path,
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p", // Garante compatibilidade com Discord Web/Mobile/iOS
		"-movflags", "+faststart", // Permite reprodução imediata antes de baixar o vídeo todo
		"-c:a", "aac",
		caminhoMp4,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("erro no ffmpeg: %v - %s", err, string(out))
	}
	return caminhoMp4, nil
}

func HandleWebm2Mp4(s *discordgo.Session, i *discordgo.InteractionCreate) {

	url, filename, err := GetURL(s, i, ".webm")
	if err != nil {
		responderErro(s, i, "❌ "+err.Error())
		return
	}

	os.MkdirAll("temp", os.ModePerm)
	caminhoWebm := filepath.Join("temp", fmt.Sprintf("%s_%s", i.ID, filename))
	defer os.Remove(caminhoWebm)

	if err := Baixar_audio(url, caminhoWebm); err != nil {
		responderErro(s, i, err.Error())
		return
	}

	caminhoMp4, err := Webm_to_Mp4(caminhoWebm)
	if err != nil {
		responderErro(s, i, "❌ Erro na conversão: "+err.Error())
		return
	}
	defer os.Remove(caminhoMp4)

	arquivoMp4, err := os.Open(caminhoMp4)
	if err != nil {
		responderErro(s, i, "Erro ao abrir mp3 gerado.")
		return
	}
	defer arquivoMp4.Close()

	nomeSaida := strings.TrimSuffix(filename, filepath.Ext(filename)) + ".mp4"
	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Files: []*discordgo.File{
			{
				Name:        nomeSaida,
				ContentType: "video/mp4",
				Reader:      arquivoMp4,
			},
		},
	})
	if err != nil {
		responderErro(s, i, "❌ O video gerado ultrapassou o limite de tamanho de upload do Discord.")
	}
}
