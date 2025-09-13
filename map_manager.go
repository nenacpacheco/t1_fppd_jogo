// concurrency.go

package main

// MapCmd é um tipo de comando para interagir com o mapa de forma segura e concorrente.
type MapCmd struct {
    Kind       MapCmdKind
    FromX, FromY int
    DX, DY       int
    PosX, PosY   int
    Elem         Elemento
    ElemID       string
    NotifyChan   chan<- ElementNotification
    Resp         chan interface{}
}

// MapCmdKind define os tipos de comandos que podem ser enviados.
type MapCmdKind int

const (
    CmdRequestMove     MapCmdKind = iota // Solicita o movimento de um elemento
    CmdSetCell                           // Altera o conteúdo de uma célula do mapa
    CmdRegisterElement                   // Registra um elemento concorrente
    CmdQueryPlayerPos                    // Consulta a posição do jogador
)

// ElementNotification é uma notificação sobre eventos que podem interessar a um elemento.
type ElementNotification struct {
    Type string
    Data interface{}
}