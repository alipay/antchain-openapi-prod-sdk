// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QuerySilentauthRealnameResponse : TeaModel {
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

        // 认证状态：INIT 已发起、ING 进行中、SUCCESS 已成功、FAIL 已失败
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 认证失败原因，status 为 FAIL 时返回
        [NameInMap("fail_reason")]
        [Validation(Required=false)]
        public string FailReason { get; set; }

        // 流程完成时间，SUCCESS 后以此为30分钟窗口起点
        [NameInMap("end_time")]
        [Validation(Required=false)]
        public string EndTime { get; set; }

    }

}
