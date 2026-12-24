// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class UploadBlockchainBotIotsuccessExpertImportResponse : TeaModel {
        // 请求唯一ID，用于链路跟踪和问题排查
        [NameInMap("req_msg_id")]
        [Validation(Required=false)]
        public string ReqMsgId { get; set; }

        // 结果码，一般OK表示调用成功
        [NameInMap("result_code")]
        [Validation(Required=false)]
        public string ResultCode { get; set; }

        // 异常信息的文本描述
        [NameInMap("result_msg")]
        [Validation(Required=false)]
        public string ResultMsg { get; set; }

        // 上传标识
        [NameInMap("upload_id")]
        [Validation(Required=true)]
        public string UploadId { get; set; }

        // 短期上传地址，只允许写入指定临时对象
        [NameInMap("upload_url")]
        [Validation(Required=true)]
        public string UploadUrl { get; set; }

        // 地址过期时间（毫秒时间戳字符串）
        [NameInMap("expires_at")]
        [Validation(Required=true)]
        public string ExpiresAt { get; set; }

    }

}
