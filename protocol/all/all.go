// Package all registers every protocol version: import it for its side effects.
package all

// NÃO FAÇA MAIS DE UMA VERSÃO CHEIA (1.1X, 1.2X, 2X.X, cada um desses fica com package próprio, 1.16.2 e 1.16.5 fica no mesmo) POR V
// Em ordem cronológica. A linha em branco impede o gofmt de misturar os grupos.
import (
	_ "github.com/ogudf/guilan/protocol/v4"  // 1.7.2 - 1.7.10
	_ "github.com/ogudf/guilan/protocol/v47" // 1.8 - 1.8.9

	_ "github.com/ogudf/guilan/protocol/v110" // 1.9 - 1.9.4, the root of the chain
	_ "github.com/ogudf/guilan/protocol/v210" // 1.10 - 1.10.2
	_ "github.com/ogudf/guilan/protocol/v316" // 1.11 - 1.11.2
	_ "github.com/ogudf/guilan/protocol/v340" // 1.12 - 1.12.2
	_ "github.com/ogudf/guilan/protocol/v404" // 1.13 - 1.13.2
	_ "github.com/ogudf/guilan/protocol/v498" // 1.14 - 1.14.4
	_ "github.com/ogudf/guilan/protocol/v578" // 1.15 - 1.15.2
	_ "github.com/ogudf/guilan/protocol/v754" // 1.16 - 1.16.5
	_ "github.com/ogudf/guilan/protocol/v755" // 1.17, 1.17.1
	_ "github.com/ogudf/guilan/protocol/v757" // 1.18 - 1.18.2
	_ "github.com/ogudf/guilan/protocol/v759" // 1.19 - 1.19.4
	_ "github.com/ogudf/guilan/protocol/v763" // 1.20 - 1.20.6
	_ "github.com/ogudf/guilan/protocol/v767" // 1.21 - 1.21.11
	_ "github.com/ogudf/guilan/protocol/v775" // 26.1 - 26.4.1

	// Snapshots de 1º de abril, sem o que eles acrescentaram.
	_ "github.com/ogudf/guilan/protocol/april/a15" // 15w14a
	_ "github.com/ogudf/guilan/protocol/april/a19" // 3D Shareware v1.34
	_ "github.com/ogudf/guilan/protocol/april/a20" // 20w14infinite
	_ "github.com/ogudf/guilan/protocol/april/a22" // 22w13oneblockatatime
	_ "github.com/ogudf/guilan/protocol/april/a23" // 23w13a_or_b
	_ "github.com/ogudf/guilan/protocol/april/a24" // 24w14potato
	_ "github.com/ogudf/guilan/protocol/april/a25" // 25w14craftmine
	_ "github.com/ogudf/guilan/protocol/april/a26" // 26w14a
)
