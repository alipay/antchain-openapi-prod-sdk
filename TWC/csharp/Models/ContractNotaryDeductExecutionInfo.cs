// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同存证代扣计划执行操作信息
    public class ContractNotaryDeductExecutionInfo : TeaModel {
        // 付款方的区块链合同签署账号
        /// <summary>
        /// <b>Example:</b>
        /// <para>someId</para>
        /// </summary>
        [NameInMap("payer_id")]
        [Validation(Required=true)]
        public string PayerId { get; set; }

        // 扣款金额，单位分
        /// <summary>
        /// <b>Example:</b>
        /// <para>100</para>
        /// </summary>
        [NameInMap("amount")]
        [Validation(Required=true)]
        public long? Amount { get; set; }

        // 扣款渠道
        /// <summary>
        /// <b>Example:</b>
        /// <para>channel</para>
        /// </summary>
        [NameInMap("channel")]
        [Validation(Required=true)]
        public string Channel { get; set; }

        // 扣款操作是否成功
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("result")]
        [Validation(Required=true)]
        public bool? Result { get; set; }

        // 扣款操作发起时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1589198173000</para>
        /// </summary>
        [NameInMap("timestamp")]
        [Validation(Required=true)]
        public string Timestamp { get; set; }

        // 代扣计划ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269_1</para>
        /// </summary>
        [NameInMap("order")]
        [Validation(Required=true)]
        public string Order { get; set; }

    }

}
