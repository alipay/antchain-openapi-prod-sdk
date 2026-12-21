// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class ExecAntcloudMarketingagentMixRenderRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 已完成的脚本任务 ID
        [NameInMap("script_task_id")]
        [Validation(Required=true)]
        public string ScriptTaskId { get; set; }

        // 要出片的脚本序号，从 1 开始、不可重复且必须存在于脚本快照；不传为全量出片
        [NameInMap("script_indexes")]
        [Validation(Required=false)]
        public List<long?> ScriptIndexes { get; set; }

    }

}
