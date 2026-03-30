// internal/pager/page.go
package pager

// PageSize defines the fixed size of a page in bytes.
// Typical databases use 4KB or 8KB, but you can adjust.
const PageSize = 4096

// Slot represents an entry in the slot directory.
// Each slot points to a record's offset and length.
type Slot struct {
    Offset int // byte offset where the record starts
    Length int // length of the record in bytes
}

// Page represents a slotted page structure.
type Page struct {
    ID          int     // unique page identifier
    FreeSpace   int     // offset to the start of free space
    Slots       []Slot  // slot directory
    Data        []byte  // raw page data (records stored here)
    IsDirty     bool    // flag for buffer pool to know if page needs flushing
}

// NewPage creates a new empty page with given ID.
func NewPage(id int) *Page {
    return &Page{
        ID:        id,
        FreeSpace: 0,
        Slots:     []Slot{},
        Data:      make([]byte, PageSize),
        IsDirty:   false,
    }
}
