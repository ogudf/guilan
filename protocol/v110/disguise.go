package v110

// A client shown a lookalike gets its real name, and may send the stack back
// (creative inventory): a signed mark turns it into the original again. Only
// marks this process wrote are accepted, so a client cannot forge items it was
// never shown. Descendants with another slot format reuse Disguise and Unmask.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ogudf/guilan/items"
	"github.com/ogudf/guilan/mcdata"
	p "github.com/ogudf/guilan/protocol"
)

const markItem, markSignature = "guilan_item", "guilan_sig"

// Enchantments the client's version lacks travel beside the ones it has, signed
// for the item, so that the creative inventory does not lose them.
const markEnchants, markEnchantsSignature = "guilan_ench", "guilan_ench_sig"

// hideEnchants adds to tag the enchantments of s that c cannot show.
func hideEnchants(c *Codec, s p.ItemStack, tag p.Compound) {
	var l []string
	for _, e := range s.Enchants {
		name := strings.TrimPrefix(e.ID, "minecraft:")
		if _, ok := c.rel.d.Enchants[mcdata.Show(mcdata.EnchantContent, c.rel.Protocol, name)]; !ok {
			l = append(l, fmt.Sprintf("%s:%d", name, e.Level))
		}
	}
	if len(l) > 0 {
		list := strings.Join(l, ",")
		tag[markEnchants] = list
		tag[markEnchantsSignature] = sign(mcdata.ItemName(s.ID)+"/"+list, 0)
	}
}

// HideEnchants is hideEnchants, for descendants with another slot format.
func HideEnchants(c *Codec, s p.ItemStack, tag p.Compound) { hideEnchants(c, s, tag) }

// Unhide gives back to a stack read from a client the enchantments hidden in
// its NBT, if this process hid them for that item.
func Unhide(s p.ItemStack, tag p.Compound) p.ItemStack {
	list, _ := tag[markEnchants].(string)
	signature, _ := tag[markEnchantsSignature].(string)
	if list == "" || !hmac.Equal([]byte(signature), []byte(sign(mcdata.ItemName(s.ID)+"/"+list, 0))) {
		return s
	}
	for _, x := range strings.Split(list, ",") {
		name, level, _ := strings.Cut(x, ":")
		if n, err := strconv.ParseInt(level, 10, 16); err == nil {
			s.Enchants = append(s.Enchants, p.Enchant{ID: name, Level: int16(n)})
		}
	}
	return s
}

var markKey = func() []byte {
	k := make([]byte, markKeySize)
	rand.Read(k)
	return k
}()

const markKeySize = 32

// LoadMarkKey signs the marks with the key kept in path, creating the file if
// there is none, so that they outlive the process. Call it before any client
// connects.
func LoadMarkKey(path string) error {
	k, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		// Written aside and linked: of two processes starting together, one
		// wins and both read the same whole file.
		var f *os.File
		if f, err = os.CreateTemp(filepath.Dir(path), ".key*"); err != nil {
			return err
		}
		defer os.Remove(f.Name())
		_, err = f.Write(markKey)
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
		if err = os.Link(f.Name(), path); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		k, err = os.ReadFile(path)
	}
	if err != nil {
		return err
	}
	if len(k) != markKeySize {
		return fmt.Errorf("%s: a key has %d bytes, not %d", path, markKeySize, len(k))
	}
	markKey = k
	return nil
}

func sign(name string, shown int32) string {
	h := hmac.New(sha256.New, markKey)
	fmt.Fprintf(h, "%s/%d", name, shown)
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// Disguise prepares a stack sent as the wire item shown: a copy named after
// what it really is, unless it has a name, and the tags to add to its NBT.
func Disguise(s p.ItemStack, shown int32) (p.ItemStack, p.Compound) {
	name := mcdata.ItemName(s.ID)
	if s.Name == nil {
		title := p.T(items.Title(name))
		title.NoItalic = true
		s.Name = &title
	}
	return s, p.Compound{markItem: name, markSignature: sign(name, shown)}
}

// Unmask restores a stack read as the wire item shown with the NBT tag. wear
// is the damage of the original item. Unmarked stacks are returned as they are.
func Unmask(s p.ItemStack, tag p.Compound, shown int32, wear func(id int32) int32) p.ItemStack {
	name, _ := tag[markItem].(string)
	signature, _ := tag[markSignature].(string)
	if name == "" || !hmac.Equal([]byte(signature), []byte(sign(name, shown))) {
		return s
	}
	id := itemIDs()[name]
	if id == 0 {
		return s
	}
	s.ID, s.Damage = id, wear(id)
	if s.Name != nil && strings.ReplaceAll(s.Name.Plain(), "§r", "") == items.Title(name) {
		s.Name = nil // the label, not a name
	}
	return s
}
