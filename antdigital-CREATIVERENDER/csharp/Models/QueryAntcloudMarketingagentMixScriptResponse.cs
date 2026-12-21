// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class QueryAntcloudMarketingagentMixScriptResponse : TeaModel {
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

        // 脚本任务 ID
        [NameInMap("task_id")]
        [Validation(Required=false)]
        public string TaskId { get; set; }

        // PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
        [NameInMap("status")]
        [Validation(Required=false)]
        public string Status { get; set; }

        // 脚本版本；首次为 1，每次重生成加 1
        [NameInMap("script_version")]
        [Validation(Required=false)]
        public long? ScriptVersion { get; set; }

        // 本次任务生成脚本条数
        [NameInMap("video_count")]
        [Validation(Required=false)]
        public long? VideoCount { get; set; }

        // 素材解析汇总
        [NameInMap("media_report")]
        [Validation(Required=false)]
        public MediaReport MediaReport { get; set; }

        // 混剪脚本列表
        [NameInMap("scripts")]
        [Validation(Required=false)]
        public List<MixScript> Scripts { get; set; }

        // 复刻场景的参考视频拆解详情；THEME 为空或不返回
        [NameInMap("analysis_detail")]
        [Validation(Required=false)]
        public string AnalysisDetail { get; set; }

        // 复刻场景的原片逐镜拆解；THEME 为空或不返回
        [NameInMap("original_storyboards")]
        [Validation(Required=false)]
        public string OriginalStoryboards { get; set; }

        // 本次脚本阶段费用，整数；向上取整，未知时不返回
        [NameInMap("current_credit")]
        [Validation(Required=false)]
        public long? CurrentCredit { get; set; }

        // FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
        [NameInMap("error_message")]
        [Validation(Required=false)]
        public string ErrorMessage { get; set; }

    }

}
