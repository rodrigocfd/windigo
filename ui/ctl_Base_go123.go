//go:build windows && go1.23

package ui

import (
	"iter"

	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/wstr"
)

// Iterates over all texts with [CB_GETLBTEXT].
//
// [CB_GETLBTEXT]: https://learn.microsoft.com/en-us/windows/win32/controls/cb-getlbtext
func (me *ComboBox) ItemsIter() iter.Seq[string] {
	return func(yield func(string) bool) {
		var wBuf wstr.BufDecoder
		wBuf.Alloc(wstr.BUF_MAX)

		for i := range me.ItemCount() {
			nChars, _ := me.Hwnd().SendMessage(co.CB_GETLBTEXTLEN, win.WPARAM(int32(i)), 0)
			wBuf.AllocAndZero(int(nChars) + 1)

			me.Hwnd().SendMessage(co.CB_GETLBTEXT,
				win.WPARAM(int32(i)), win.LPARAM(wBuf.Ptr()))

			if !yield(wBuf.String()) {
				break
			}
		}
	}
}

// Iterates over all items.
func (me *ListView) ItemsIter() iter.Seq[ListViewItem] {
	return func(yield func(ListViewItem) bool) {
		for i := range me.ItemCount() {
			if !yield(me.Item(i)) {
				break
			}
		}
	}
}

// Iterates over the selected items with [LVM_GETNEXTITEM].
//
// [LVM_GETNEXTITEM]: https://learn.microsoft.com/en-us/windows/win32/controls/lvm-getnextitem
func (me *ListView) SelectedItemsIter() iter.Seq[ListViewItem] {
	return func(yield func(ListViewItem) bool) {
		idx := -1
		for {
			idxRet, _ := me.Hwnd().SendMessage(co.LVM_GETNEXTITEM,
				win.WPARAM(int32(idx)), win.LPARAM(co.LVNI_SELECTED))
			idx = int(idxRet)
			if idx == -1 {
				break
			}
			if !yield(me.Item(idx)) {
				break
			}
		}
	}
}

// Iterates over the root items with [TVM_GETNEXTITEM].
//
// [TVM_GETNEXTITEM]: https://learn.microsoft.com/en-us/windows/win32/controls/tvm-getnextitem
func (me *TreeView) RootsIter() iter.Seq[TreeViewItem] {
	root := TreeViewItem{me, win.HTREEITEM(0)}
	return root.ChildrenIter()
}

// Iterates over the child items with [TVM_GETNEXTITEM].
//
// [TVM_GETNEXTITEM]: https://learn.microsoft.com/en-us/windows/win32/controls/tvm-getnextitem
func (me TreeViewItem) ChildrenIter() iter.Seq[TreeViewItem] {
	return func(yield func(TreeViewItem) bool) {
		hItem, _ := me.owner.hWnd.SendMessage(co.TVM_GETNEXTITEM,
			win.WPARAM(co.TVGN_CHILD), win.LPARAM(me.hItem)) // retrieve first child
		hasSibling := hItem != 0 // has first child?

		for hasSibling {
			if !yield(me.owner.Item(win.HTREEITEM(hItem))) {
				break
			}

			hItem, _ = me.owner.hWnd.SendMessage(co.TVM_GETNEXTITEM,
				win.WPARAM(co.TVGN_NEXT), win.LPARAM(hItem)) // retrieve next siblings
			hasSibling = hItem != 0
		}
	}
}
