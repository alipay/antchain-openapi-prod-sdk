// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 核验结果
    public class NotaryCheckResult : TeaModel {
        // 存证所在区块高度
        /// <summary>
        /// <b>Example:</b>
        /// <para>8888</para>
        /// </summary>
        [NameInMap("block_height")]
        [Validation(Required=true)]
        public long? BlockHeight { get; set; }

        // 核验结果错误码
        /// <summary>
        /// <b>Example:</b>
        /// <para>错误码</para>
        /// </summary>
        [NameInMap("error_code")]
        [Validation(Required=true)]
        public long? ErrorCode { get; set; }

        // 错误信息
        /// <summary>
        /// <b>Example:</b>
        /// <para>Permission denied</para>
        /// </summary>
        [NameInMap("error_message")]
        [Validation(Required=true)]
        public string ErrorMessage { get; set; }

        // 存证时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>2020-01-08 11:48:21</para>
        /// </summary>
        [NameInMap("notary_time")]
        [Validation(Required=true, Pattern="\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")]
        public string NotaryTime { get; set; }

        // 存证类型
        /// <summary>
        /// <b>Example:</b>
        /// <para>FileNotary</para>
        /// </summary>
        [NameInMap("notary_type")]
        [Validation(Required=true)]
        public string NotaryType { get; set; }

        // 核验是否成功
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("result")]
        [Validation(Required=true)]
        public bool? Result { get; set; }

        // 存证事务ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>1a273ba1-b4c2-4bfe-93fc-c5997f3bcee9</para>
        /// </summary>
        [NameInMap("transaction_id")]
        [Validation(Required=true)]
        public string TransactionId { get; set; }

        // 交易哈希
        /// <summary>
        /// <b>Example:</b>
        /// <para>aac0cf38b6072352f6b3be4cc0a3cf3950058472eacdda91e6723d75e2994567</para>
        /// </summary>
        [NameInMap("tx_hash")]
        [Validation(Required=true)]
        public string TxHash { get; set; }

        // 区块哈希
        /// <summary>
        /// <b>Example:</b>
        /// <para>c3a50d4a7b521d4de13cefb02e5368b616e619d8fab5469298facacfbb39239b</para>
        /// </summary>
        [NameInMap("block_hash")]
        [Validation(Required=true)]
        public string BlockHash { get; set; }

        // 存证阶段
        /// <summary>
        /// <b>Example:</b>
        /// <para>start</para>
        /// </summary>
        [NameInMap("phase")]
        [Validation(Required=true)]
        public string Phase { get; set; }

    }

}
