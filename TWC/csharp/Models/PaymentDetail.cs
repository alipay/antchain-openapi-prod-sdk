// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 支付扣款详情
    public class PaymentDetail : TeaModel {
        // 业务自定义扣款id，长度不能超过64
        /// <summary>
        /// <b>Example:</b>
        /// <para>miivpw2345678</para>
        /// </summary>
        [NameInMap("biz_trade_id")]
        [Validation(Required=true)]
        public string BizTradeId { get; set; }

        // 扣款期数
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("period")]
        [Validation(Required=true)]
        public long? Period { get; set; }

        // 支付金额，单位：分
        /// <summary>
        /// <b>Example:</b>
        /// <para>1200</para>
        /// </summary>
        [NameInMap("pay_money")]
        [Validation(Required=true)]
        public long? PayMoney { get; set; }

        // 计划扣款时间，格式"yyyy-MM-dd HH:mm:ss"
        /// <summary>
        /// <b>Example:</b>
        /// <para>2022-01-19 12:00:00</para>
        /// </summary>
        [NameInMap("pay_date")]
        [Validation(Required=true)]
        public string PayDate { get; set; }

    }

}
