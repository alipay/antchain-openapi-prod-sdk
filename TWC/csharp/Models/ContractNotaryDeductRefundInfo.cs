// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 电子合同存证代扣计划退款信息
    public class ContractNotaryDeductRefundInfo : TeaModel {
        // PAYERIDNUMBER
        /// <summary>
        /// <b>Example:</b>
        /// <para>付款方ID</para>
        /// </summary>
        [NameInMap("payer_id")]
        [Validation(Required=true)]
        public string PayerId { get; set; }

        // 退款金额，单位分
        /// <summary>
        /// <b>Example:</b>
        /// <para>100</para>
        /// </summary>
        [NameInMap("amount")]
        [Validation(Required=true)]
        public long? Amount { get; set; }

        // 代扣计划ID
        /// <summary>
        /// <b>Example:</b>
        /// <para>04181b49ee5d7eb0099a289ac8a45df6afb5aa2679c5284444698a9790099269_1</para>
        /// </summary>
        [NameInMap("order")]
        [Validation(Required=true)]
        public string Order { get; set; }

        // 退款操作发起时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1589198173000</para>
        /// </summary>
        [NameInMap("timestamp")]
        [Validation(Required=true)]
        public string Timestamp { get; set; }

    }

}
