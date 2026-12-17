// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 案件进度查询返回结果
    public class MediationCaseDetailInfo : TeaModel {
        // 案件编码
        /// <summary>
        /// <b>Example:</b>
        /// <para>测试案件编号001</para>
        /// </summary>
        [NameInMap("case_number")]
        [Validation(Required=true)]
        public string CaseNumber { get; set; }

        // 案号
        /// <summary>
        /// <b>Example:</b>
        /// <para>(2021)互调001号</para>
        /// </summary>
        [NameInMap("case_code")]
        [Validation(Required=true)]
        public string CaseCode { get; set; }

        // 案由
        /// <summary>
        /// <b>Example:</b>
        /// <para>金融合同纠纷</para>
        /// </summary>
        [NameInMap("cause_action_name")]
        [Validation(Required=true)]
        public string CauseActionName { get; set; }

        // 案件状态
        /// <summary>
        /// <b>Example:</b>
        /// <para>已提交</para>
        /// </summary>
        [NameInMap("case_tatus")]
        [Validation(Required=true)]
        public string CaseTatus { get; set; }

        // 调解平台
        /// <summary>
        /// <b>Example:</b>
        /// <para>北京版权调解中心</para>
        /// </summary>
        [NameInMap("mediation_platform")]
        [Validation(Required=true)]
        public string MediationPlatform { get; set; }

        // 调解机构
        /// <summary>
        /// <b>Example:</b>
        /// <para>XX云调中心</para>
        /// </summary>
        [NameInMap("mediation_org")]
        [Validation(Required=true)]
        public string MediationOrg { get; set; }

        // 调解员
        /// <summary>
        /// <b>Example:</b>
        /// <para>调解员1</para>
        /// </summary>
        [NameInMap("mediator")]
        [Validation(Required=true)]
        public string Mediator { get; set; }

        // 申请时间
        /// <summary>
        /// <b>Example:</b>
        /// <para>1611545931418</para>
        /// </summary>
        [NameInMap("apply_time")]
        [Validation(Required=true)]
        public long? ApplyTime { get; set; }

        // 调解结果
        /// <summary>
        /// <b>Example:</b>
        /// <para>调解成功</para>
        /// </summary>
        [NameInMap("mediation_result")]
        [Validation(Required=true)]
        public string MediationResult { get; set; }

        // 申请人意向金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>8500.21</para>
        /// </summary>
        [NameInMap("accuser_intent_amount")]
        [Validation(Required=true)]
        public long? AccuserIntentAmount { get; set; }

        // 被申请人意向金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>7800.34</para>
        /// </summary>
        [NameInMap("accused_intent_amount")]
        [Validation(Required=true)]
        public long? AccusedIntentAmount { get; set; }

        // 和解金额
        /// <summary>
        /// <b>Example:</b>
        /// <para>8213.12</para>
        /// </summary>
        [NameInMap("mediation_amount")]
        [Validation(Required=true)]
        public long? MediationAmount { get; set; }

        // 已确认事实
        /// <summary>
        /// <b>Example:</b>
        /// <para>证据1、2、3的三性双方已确认</para>
        /// </summary>
        [NameInMap("confirm_fact")]
        [Validation(Required=true)]
        public string ConfirmFact { get; set; }

        // 调解协议（已达成调解协议或未达成原因）
        /// <summary>
        /// <b>Example:</b>
        /// <para>双方同意减免10%的费用,以7800.34元达成调解协议</para>
        /// </summary>
        [NameInMap("mediation_agreement")]
        [Validation(Required=true)]
        public string MediationAgreement { get; set; }

    }

}
