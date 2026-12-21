// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class ExecAntcloudMarketingagentMixRegenerateRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 作为基底的脚本任务 ID；须为当前最新已完成脚本
        [NameInMap("script_task_id")]
        [Validation(Required=true)]
        public string ScriptTaskId { get; set; }

        // all（全部重写）/ partial（局部重写）
        [NameInMap("regen_scope")]
        [Validation(Required=true)]
        public string RegenScope { get; set; }

        // partial 时必填，从 1 开始、不可重复，且必须存在于脚本快照；all 时不能传
        [NameInMap("script_indexes")]
        [Validation(Required=false)]
        public List<long?> ScriptIndexes { get; set; }

        // 重写方向，例如“更强调价格优势，节奏更快”
        [NameInMap("optimization_direction")]
        [Validation(Required=false)]
        public string OptimizationDirection { get; set; }

        // 新的主题描述；不传沿用基底脚本的主题
        [NameInMap("prompt")]
        [Validation(Required=false)]
        public string Prompt { get; set; }

    }

}
