// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 定时任务项（IoTAgent task.list 响应 items 元素）
    public class OpenApiTaskItem : TeaModel {
        // 任务 ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>task-8f3a2c</para>
        /// </summary>
        [NameInMap("task_id")]
        [Validation(Required=true)]
        public string TaskId { get; set; }

        // 业务幂等键；同一指令重复发起不重复注册
        /// <summary>
        /// <b>Example:</b>
        /// <para>remind-medicine-0800</para>
        /// </summary>
        [NameInMap("business_key")]
        [Validation(Required=false)]
        public string BusinessKey { get; set; }

        // 任务标题
        /// <summary>
        /// <b>Example:</b>
        /// <para>吃药提醒</para>
        /// </summary>
        [NameInMap("title")]
        [Validation(Required=true)]
        public string Title { get; set; }

        // 任务类型（对话内注册的提醒类为 SCHEDULE_REMINDER）
        /// <summary>
        /// <b>Example:</b>
        /// <para>SCHEDULE_REMINDER</para>
        /// </summary>
        [NameInMap("task_type")]
        [Validation(Required=true)]
        public string TaskType { get; set; }

        // 任务状态：ACTIVE/PAUSED/CANCELLED
        /// <summary>
        /// <b>Example:</b>
        /// <para>ACTIVE</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 触发类型：CRON 周期 / AT 一次性
        /// <summary>
        /// <b>Example:</b>
        /// <para>CRON</para>
        /// </summary>
        [NameInMap("trigger_type")]
        [Validation(Required=true)]
        public string TriggerType { get; set; }

        // cron 表达式（CRON 任务，6 位 quartz 格式；AT 任务为空）
        /// <summary>
        /// <b>Example:</b>
        /// <para>0 0 20 * * ?</para>
        /// </summary>
        [NameInMap("cron_expr")]
        [Validation(Required=false)]
        public string CronExpr { get; set; }

        // 一次性触发时间（AT 任务，ISO-8601；CRON 任务为空）
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-11-28T08:00:00+08:00</para>
        /// </summary>
        [NameInMap("fire_at")]
        [Validation(Required=false)]
        public string FireAt { get; set; }

        // 下次触发时间（ISO-8601；已暂停/取消为空）
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-11-27T20:00:00+08:00</para>
        /// </summary>
        [NameInMap("next_fire_at")]
        [Validation(Required=false)]
        public string NextFireAt { get; set; }

        // 任务过期时间（ISO-8601，可空）
        /// <summary>
        /// <b>Example:</b>
        /// <para>2026-12-31T23:59:59+08:00</para>
        /// </summary>
        [NameInMap("expire_at")]
        [Validation(Required=false)]
        public string ExpireAt { get; set; }

    }

}
