// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    // Turn 级 token 汇总（首段与所有续接之和）；推理/缓存分项仅在可确认时返回
    public class TurnUsageTotal : TeaModel {
        // 输入 token 合计
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("input_tokens")]
        [Validation(Required=true)]
        public long? InputTokens { get; set; }

        // 输出 token 合计
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("output_tokens")]
        [Validation(Required=true)]
        public long? OutputTokens { get; set; }

        // token 总量合计
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("total_tokens")]
        [Validation(Required=true)]
        public long? TotalTokens { get; set; }

        // 推理 token；口径未知时不返回，不代表 0
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("reasoning_tokens")]
        [Validation(Required=false)]
        public long? ReasoningTokens { get; set; }

        // 缓存命中 token；口径未知时不返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("cached_read_tokens")]
        [Validation(Required=false)]
        public long? CachedReadTokens { get; set; }

        // 缓存写入 token；口径未知时不返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>undefined</para>
        /// </summary>
        [NameInMap("cached_write_tokens")]
        [Validation(Required=false)]
        public long? CachedWriteTokens { get; set; }

    }

}
