// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同代扣计划取消操作信息
    public class ContractNotaryDeductCancelInfo : TeaModel {
        // 付款方的区块链合同签署账号
        /// <summary>
        /// <b>Example:</b>
        /// <para>someId</para>
        /// </summary>
        [NameInMap("payer_id")]
        [Validation(Required=true)]
        public string PayerId { get; set; }

        // 是否取消成功
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("cancel_status")]
        [Validation(Required=true)]
        public bool? CancelStatus { get; set; }

        // 取消操作发起时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1589198173000</para>
        /// </summary>
        [NameInMap("timestamp")]
        [Validation(Required=true)]
        public string Timestamp { get; set; }

        // 代扣订单号，多个订单号之间以‘,’隔开
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269_1</para>
        /// </summary>
        [NameInMap("orders")]
        [Validation(Required=true)]
        public string Orders { get; set; }

    }

}
