// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // 一次真实模型调用的结算明细
    public class TurnUsageModelCall : TeaModel {
        // 模型调用唯一标识，用于对账
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("model_call_id")]
        [Validation(Required=true)]
        public string ModelCallId { get; set; }

        // 模型名
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("model")]
        [Validation(Required=false)]
        public string Model { get; set; }

        // 调用执行状态：COMPLETED/FAILED/CANCELLED/UNKNOWN，不决定是否计费
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("status")]
        [Validation(Required=true)]
        public string Status { get; set; }

        // 输入 token
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("input_tokens")]
        [Validation(Required=false)]
        public long? InputTokens { get; set; }

        // 输出 token
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("output_tokens")]
        [Validation(Required=false)]
        public long? OutputTokens { get; set; }

        // token 总量
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("total_tokens")]
        [Validation(Required=false)]
        public long? TotalTokens { get; set; }

        // 推理 token；未知不返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("reasoning_tokens")]
        [Validation(Required=false)]
        public long? ReasoningTokens { get; set; }

        // 缓存命中 token；未知不返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("cached_read_tokens")]
        [Validation(Required=false)]
        public long? CachedReadTokens { get; set; }

        // 缓存写入 token；未知不返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("cached_write_tokens")]
        [Validation(Required=false)]
        public long? CachedWriteTokens { get; set; }

        // 本次模型调用耗时（毫秒）
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("model_duration_ms")]
        [Validation(Required=false)]
        public long? ModelDurationMs { get; set; }

    }

}
