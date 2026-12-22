//go:build js && wasm

package main

func main() {
	if err := newApp().Mount("#app"); err != nil {
		println(err.Error())
	}
}
