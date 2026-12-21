// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class QueryAntcloudMarketingagentCreativeMaterialtemplateResponse : TeaModel {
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

        // PENDING（排队中）、PROCESSING（处理中）、FAILED（处理失败）、SUBMIT_UNKNOWN（提交结果待核查，请勿重复提交）。查询时确认任务处理成功后，才存为参考素材；保存成功返回 COMPLETED 和 material_id。其他状态只返回 status。
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 仅当 status 为 COMPLETED 时返回。查询确认处理成功后，将模板存为参考素材（REFERENCE_STYLE）所得的素材 ID，可用于后续创作引用。按 task_id 仅保存一份，重复或并发查询均复用同一 material_id。
        [NameInMap("material_id")]
        [Validation(Required=false)]
        public string MaterialId { get; set; }

    }

}
