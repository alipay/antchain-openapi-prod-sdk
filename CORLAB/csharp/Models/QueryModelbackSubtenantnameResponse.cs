// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CORLAB.Models
{
    public class QueryModelbackSubtenantnameResponse : TeaModel {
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

        // 用于判断是否为渠道租户，如果是渠道租户=true，如果是直客则返回false
        [NameInMap("channel_tenant")]
        [Validation(Required=false)]
        public string ChannelTenant { get; set; }

        // 返回的是该渠道租户下的二级租户信息
        [NameInMap("sub_tenant_names")]
        [Validation(Required=false)]
        public List<string> SubTenantNames { get; set; }

    }

}
