// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 短租风控策略
    public class RentalRiskStrategy : TeaModel {
        // 最小分数
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("min_score")]
        [Validation(Required=true)]
        public long? MinScore { get; set; }

        // 最大分数
        /// <summary>
        /// <b>Example:</b>
        /// <para>20</para>
        /// </summary>
        [NameInMap("max_score")]
        [Validation(Required=true)]
        public long? MaxScore { get; set; }

        // RATIO（按比例）
        // FIXED（固定金额）
        // action==PASS 必填
        /// <summary>
        /// <b>Example:</b>
        /// <para>RATIO</para>
        /// </summary>
        [NameInMap("free_deposit_type")]
        [Validation(Required=false)]
        public string FreeDepositType { get; set; }

        // RATIO 时传 (0,100]，100表示100%，85表示85%；
        // FIXED 时传金额（分）；
        // action==PASS 必填
        /// <summary>
        /// <b>Example:</b>
        /// <para>85</para>
        /// </summary>
        [NameInMap("free_deposit_value")]
        [Validation(Required=false)]
        public long? FreeDepositValue { get; set; }

        // PASS 
        // REJECT
        /// <summary>
        /// <b>Example:</b>
        /// <para>PASS</para>
        /// </summary>
        [NameInMap("action")]
        [Validation(Required=true)]
        public string Action { get; set; }

        // 风控区间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("risk_rank")]
        [Validation(Required=true)]
        public long? RiskRank { get; set; }

    }

}
