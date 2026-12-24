// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class UploadBlockchainBotIotsuccessExpertImportRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 云实例ID，认证租户内归属校验
        [NameInMap("instance_id")]
        [Validation(Required=true)]
        public string InstanceId { get; set; }

        // 专家包ZIP文件名
        [NameInMap("file_name")]
        [Validation(Required=true)]
        public string FileName { get; set; }

        // 文件字节数
        [NameInMap("content_length")]
        [Validation(Required=true)]
        public long? ContentLength { get; set; }

        // 文件SHA-256摘要，十六进制小写
        [NameInMap("sha256")]
        [Validation(Required=true)]
        public string Sha256 { get; set; }

    }

}
