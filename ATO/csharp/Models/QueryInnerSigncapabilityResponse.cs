// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class QueryInnerSigncapabilityResponse : TeaModel {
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

        // 配置版本
        [NameInMap("config_version")]
        [Validation(Required=false)]
        public string ConfigVersion { get; set; }

        // 能力开关列表
        [NameInMap("capabilities")]
        [Validation(Required=false)]
        public List<SignCapabilityItem> Capabilities { get; set; }

        // 能力命中原因列表，仅排查用
        [NameInMap("reasons")]
        [Validation(Required=false)]
        public List<SignCapabilityReason> Reasons { get; set; }

    }

}
