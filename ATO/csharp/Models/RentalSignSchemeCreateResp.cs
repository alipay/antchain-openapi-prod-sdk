// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 建单结果
    public class RentalSignSchemeCreateResp : TeaModel {
        // 签约单号，供对账与排查；后续改方案、发起、查询均以 order_id 定位
        /// <summary>
        /// <b>Example:</b>
        /// <para>RS20261112000123</para>
        /// </summary>
        [NameInMap("sign_no")]
        [Validation(Required=false)]
        public string SignNo { get; set; }

        // 签约单状态，见 SignStatusEnum；创建成功后为 INIT，重复建单回显当前实际状态
        /// <summary>
        /// <b>Example:</b>
        /// <para>INIT</para>
        /// </summary>
        [NameInMap("sign_status")]
        [Validation(Required=false)]
        public string SignStatus { get; set; }

        // 落库的押金方案,DEPOSIT_FREE（仅免押）/ PREAUTH_ONLY（仅预授权）/ FREE_WITH_PREAUTH（免押&预授权）
        /// <summary>
        /// <b>Example:</b>
        /// <para>DEPOSIT_FREE</para>
        /// </summary>
        [NameInMap("deposit_type")]
        [Validation(Required=false)]
        public string DepositType { get; set; }

        // 落库的信用减免金额（分），供确认页与合同展示
        /// <summary>
        /// <b>Example:</b>
        /// <para>20000</para>
        /// </summary>
        [NameInMap("credit_reduce_amount")]
        [Validation(Required=false)]
        public long? CreditReduceAmount { get; set; }

        // 动作集：是否需要预授权冻结（INIT 阶段由改方案重算，发起后不可变）
        /// <summary>
        /// <b>Example:</b>
        /// <para>true</para>
        /// </summary>
        [NameInMap("need_preauth")]
        [Validation(Required=false)]
        public bool? NeedPreauth { get; set; }

        // 动作集：是否需要代扣签约（含信用减免的方案为 true）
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

    }

}
