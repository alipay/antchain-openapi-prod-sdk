// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 方案快照与动作集
    public class RentalSignSchemeResp : TeaModel {
        // 修改后的押金方案，同入参
        /// <summary>
        /// <b>Example:</b>
        /// <para>PREAUTH_ONLY</para>
        /// </summary>
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 经校验落库的信用减免金额（分）
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 动作集：是否需要预授权冻结
        /// <summary>
        /// <b>Example:</b>
        /// <para>true</para>
        /// </summary>
        [NameInMap("need_preauth")]
        [Validation(Required=false)]
        public bool? NeedPreauth { get; set; }

        // 动作集：是否需要代扣签约（含信用减免的方案为 true；组合方案的代扣与预授权一并发起）
        /// <summary>
        /// <b>Example:</b>
        /// <para>true</para>
        /// </summary>
        [NameInMap("need_withhold")]
        [Validation(Required=false)]
        public bool? NeedWithhold { get; set; }

        // 动作集：是否需要合同签署（由订单进件时的 contractEnabled 决定，不由本接口修改）
        /// <summary>
        /// <b>Example:</b>
        /// <para>true</para>
        /// </summary>
        [NameInMap("need_contract")]
        [Validation(Required=false)]
        public bool? NeedContract { get; set; }

        // 合同签署完成后的回跳地址，用于小程序在合同签署完成后跳回；由订单快照的回跳配置生成，不经商家传入。本方案不含合同时为空
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://m.taobao.com/rental/confirm?orderId=2026111200012345">https://m.taobao.com/rental/confirm?orderId=2026111200012345</a></para>
        /// </summary>
        [NameInMap("return_url")]
        [Validation(Required=false)]
        public string ReturnUrl { get; set; }

    }

}
