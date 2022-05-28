package utility

import "C"
import "fmt"

// ExtlibCall :
func ExtlibCall() {

	//if !checkFileIsExist(pLocalFilePath) {
	handle := C.dlopen(C.CString("./extlib/libCPClient_x64.so"), C.RTLD_LAZY)
	str_length_ptr := C.dlsym(handle, C.CString("str_length"))
	result := C.str_length(str_length_ptr, C.CString("Hello World!"))
	fmt.Println(result) // prints 12
	//}
}
