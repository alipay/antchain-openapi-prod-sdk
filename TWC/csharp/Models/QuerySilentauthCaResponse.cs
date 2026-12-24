// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class QuerySilentauthCaResponse : TeaModel {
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

        // 机构账号ID
        [NameInMap("organization_id")]
        [Validation(Required=false)]
        public string OrganizationId { get; set; }

        // 统一社会信用代码
        [NameInMap("id_number")]
        [Validation(Required=false)]
        public string IdNumber { get; set; }

        // 企业名称
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // CA证书有效期开始时间（yyyy-mm-dd）
        [NameInMap("start_time")]
        [Validation(Required=false)]
        public string StartTime { get; set; }

        // CA证书有效期结束时间（yyyy-mm-dd）
        [NameInMap("end_time")]
        [Validation(Required=false)]
        public string EndTime { get; set; }

    }

}
