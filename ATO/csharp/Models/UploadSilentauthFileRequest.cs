// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class UploadSilentauthFileRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 文件名称，必须带真实扩展名，不含特殊字符及 emoji
        [NameInMap("file_name")]
        [Validation(Required=true)]
        public string FileName { get; set; }

        // 文件大小，单位 byte，不超过 20MB
        [NameInMap("file_size")]
        [Validation(Required=true)]
        public long? FileSize { get; set; }

        // 文件 MD5 的 base64 编码，PUT 直传请求头须一致
        [NameInMap("content_md5")]
        [Validation(Required=true)]
        public string ContentMd5 { get; set; }

        // 文件 MIME 类型，与 PUT 直传请求头一致
        [NameInMap("content_type")]
        [Validation(Required=true)]
        public string ContentType { get; set; }

        // 是否转 PDF，默认 false，建议本地预转 PDF
        [NameInMap("convert2_pdf")]
        [Validation(Required=false)]
        public bool? Convert2Pdf { get; set; }

    }

}
