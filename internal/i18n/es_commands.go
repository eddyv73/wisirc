package i18n

// The command list shown while typing "/" (commands.Catalog).
func init() {
	add("es", map[string]string{
		"  /                  list the commands; type to filter, Tab or Enter to pick": "  /                  lista los comandos; escribe para filtrar, Tab o Enter para elegir",

		"<nick>":                       "<nick>",
		"<name|host> [port] [options]": "<nombre|host> [puerto] [opciones]",
		"halloy [file]":                "halloy [archivo]",
		"#channel[,#other] [key]":      "#canal[,#otro] [clave]",
		"<nick> [reason]":              "<nick> [razón]",
		"<action>":                     "<acción>",
		"[target] <modes> [args]":      "[objetivo] <modos> [args]",
		"<nick|#channel> <text>":       "<nick|#canal> <texto>",
		"<new>":                        "<nuevo>",
		"[#channel] [message]":         "[#canal] [mensaje]",
		"<nick> [text]":                "<nick> [texto]",
		"[message]":                    "[mensaje]",
		"<IRC line>":                   "<línea IRC>",
		"[name]":                       "[nombre]",
		"[#channel] [text]":            "[#canal] [texto]",

		"Ban a nick from this channel":            "Banear un nick de este canal",
		"Close this window (leaves the channel)":  "Cerrar esta ventana (sale del canal)",
		"Connect to a saved server or a new one":  "Conectar a un servidor guardado o a uno nuevo",
		"Show the servers dashboard":              "Mostrar el panel de servidores",
		"Save your servers as a Halloy config":    "Guardar tus servidores como config de Halloy",
		"[number|name]":                           "[número|nombre]",
		"Go to a channel or private chat":         "Ir a un canal o privado",
		"Keys, mouse and commands":                "Teclas, mouse y comandos",
		"Join a channel":                          "Entrar a un canal",
		"Kick a nick from this channel":           "Expulsar a un nick de este canal",
		"Change the language":                     "Cambiar el idioma",
		"Send an action (* you waves)":            "Enviar una acción (* tú saludas)",
		"Change channel or user modes":            "Cambiar modos de canal o de usuario",
		"Send a message without opening a window": "Enviar un mensaje sin abrir ventana",
		"Change your nick":                        "Cambiar tu nick",
		"Leave a channel":                         "Salir de un canal",
		"Open a private conversation":             "Abrir una conversación privada",
		"Disconnect everything and close wisirc":  "Desconectar todo y cerrar wisirc",
		"Send a raw IRC line":                     "Enviar una línea IRC tal cual",
		"Change the colors":                       "Cambiar los colores",
		"Show or change the topic":                "Ver o cambiar el tema del canal",
		"Install the newest wisirc":               "Instalar la versión más nueva de wisirc",
		"Who is this nick":                        "Quién es este nick",
	})
}
