// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.MEDISAAS.Models
{
    public class ImportAntdigitalIntellidoctorHealthInsightsResponse : TeaModel {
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

        // 成功接收入库的数据条数
        [NameInMap("accepted")]
        [Validation(Required=false)]
        public long? Accepted { get; set; }

        // 校验不通过被拒绝条数
        [NameInMap("rejected")]
        [Validation(Required=false)]
        public long? Rejected { get; set; }

        // 拒绝明细列表（仅 rejected > 0 时返回）
        [NameInMap("errors")]
        [Validation(Required=false)]
        public List<RejectDetail> Errors { get; set; }

    }

}
