package app_conf

const FileSavePath = "public"
const FilePathCreateByDay = true  //create day's privilige is higher than date, if this on the following Date will be no longer avail
const FilePathCreateByDate = true //if you want to save the file into current month's folder, make sure you have turn this on and deactivated the CreateByDay setting
const FileNameSecurity = true     //this will turn original file name into MD5 to avoid path attack

// UploadMaxSize 是单个上传文件的大小上限。
const UploadMaxSize = 32 << 20

// UploadAllowExts 是允许上传的扩展名白名单，必须全部小写。
// FileSavePath 通常会被静态服务器直接托管，放行可执行或可渲染的类型会导致存储型 XSS 乃至 RCE。
// 已移除 .txt / .csv：静态服务器常按文件内容猜测 MIME，纯文本里嵌 HTML 可导致存储型 XSS。
var UploadAllowExts = []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".pdf", ".zip"}
