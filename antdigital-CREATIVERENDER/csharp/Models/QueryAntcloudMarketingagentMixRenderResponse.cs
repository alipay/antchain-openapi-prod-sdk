// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class QueryAntcloudMarketingagentMixRenderResponse : TeaModel {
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

        // 渲染任务 ID
        [NameInMap("task_id")]
        [Validation(Required=false)]
        public string TaskId { get; set; }

        // PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 成功生成的成片列表，按脚本序号升序返回
        [NameInMap("outputs")]
        [Validation(Required=false)]
        public List<VideoOutput> Outputs { get; set; }

        // 未生成成片的脚本列表
        [NameInMap("failed_scripts")]
        [Validation(Required=false)]
        public List<FailedScript> FailedScripts { get; set; }

        // 成功生成视频条数
        [NameInMap("generated_count")]
        [Validation(Required=false)]
        public long? GeneratedCount { get; set; }

        // 仅本次渲染阶段费用，整数；向上取整，未知时不返回
        [NameInMap("current_credit")]
        [Validation(Required=false)]
        public long? CurrentCredit { get; set; }

        // FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
        [NameInMap("error_message")]
        [Validation(Required=false)]
        public string ErrorMessage { get; set; }

    }

}
