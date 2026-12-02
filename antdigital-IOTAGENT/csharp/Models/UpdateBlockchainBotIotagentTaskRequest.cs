// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class UpdateBlockchainBotIotagentTaskRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 任务 ID（对话轨迹或 task.list 获取）
        [NameInMap("task_id")]
        [Validation(Required=true)]
        public string TaskId { get; set; }

        // 新标题；省略不修改
        [NameInMap("title")]
        [Validation(Required=false)]
        public string Title { get; set; }

        // 新内容（提醒事项文本）；省略不修改
        [NameInMap("content")]
        [Validation(Required=false)]
        public string Content { get; set; }

        // 新 cron 表达式（仅 CRON 周期任务可改，6 位 quartz 格式）；省略不修改
        [NameInMap("cron_expr")]
        [Validation(Required=false)]
        public string CronExpr { get; set; }

        // 新一次性触发时间（仅 AT 一次性任务可改，ISO-8601）；省略不修改
        [NameInMap("fire_at")]
        [Validation(Required=false)]
        public string FireAt { get; set; }

        // 启停：true 恢复调度 / false 暂停；省略不改启停状态
        [NameInMap("enabled")]
        [Validation(Required=false)]
        public string Enabled { get; set; }

    }

}
