// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.SKINTELLIDOCTOR.Models
{
    public class QueryAntdigitalIntellidoctorReportHealthResponse : TeaModel {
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

        // 响应状态
        [NameInMap("success")]
        [Validation(Required=false)]
        public bool? Success { get; set; }

        // 响应码
        [NameInMap("code")]
        [Validation(Required=false)]
        public long? Code { get; set; }

        // 数据包
        [NameInMap("data")]
        [Validation(Required=false)]
        public string Data { get; set; }

    }

}
