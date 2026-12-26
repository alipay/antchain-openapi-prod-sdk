// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.BOT.Models
{
    public class ExecUcAuthResponse : TeaModel {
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

        // 个人会话凭据，2 小时有效
        [NameInMap("consumer_token")]
        [Validation(Required=false)]
        public string ConsumerToken { get; set; }

        // 固定 "7200"
        [NameInMap("expires_in")]
        [Validation(Required=false)]
        public string ExpiresIn { get; set; }

        // 是否本次首次开户
        [NameInMap("created")]
        [Validation(Required=false)]
        public bool? Created { get; set; }

    }

}
