// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 租赁宝plus保单详情
    public class InsuranceRecordInfo : TeaModel {
        // bcl订单id
        /// <summary>
        /// <b>Example:</b>
        /// <para>PROD12312312311232</para>
        /// </summary>
        [NameInMap("order_id")]
        [Validation(Required=true)]
        public string OrderId { get; set; }

        // 保险单号
        /// <summary>
        /// <b>Example:</b>
        /// <para>1231234343423423</para>
        /// </summary>
        [NameInMap("bcl_insurance_record_id")]
        [Validation(Required=true)]
        public string BclInsuranceRecordId { get; set; }

        // 投保人信息
        [NameInMap("holder")]
        [Validation(Required=true)]
        public BclInsuranceUserInfo Holder { get; set; }

        // 被保人信息
        [NameInMap("insured")]
        [Validation(Required=true)]
        public BclInsuranceUserInfo Insured { get; set; }

        // 保司信息
        [NameInMap("insurancer")]
        [Validation(Required=true)]
        public BclInsuranceUserInfo Insurancer { get; set; }

        // 保单状态
        // RECORD_INSURE_INIT: 投保流程初始化
        // RECORD_INSURE_TOBE: 待投保
        // RECORD_INSURE_EXCHANGE_SUCC: 投保申请成功
        // RECORD_INSURE_EXCHANGE_FAIL: 投保申请失败
        // RECORD_INSURE_SUCC: 投保成功
        // RECORD_INSURE_FAIL: 投保失败
        // RECORD_CANCEL_INIT: 退保初始
        // RECORD_CANCEL_SUCC: 退保成功
        // RECORD_CANCEL_FAIL: 退保失败
        /// <summary>
        /// <b>Example:</b>
        /// <para>RECORD_INSURE_SUCC</para>
        /// </summary>
        [NameInMap("insurance_status")]
        [Validation(Required=true)]
        public string InsuranceStatus { get; set; }

        // 起保时间
        // 格式: yyyy-MM-dd HH:mm:ss
        /// <summary>
        /// <b>Example:</b>
        /// <para>2023-04-05 12:12:23</para>
        /// </summary>
        [NameInMap("insurance_start_time")]
        [Validation(Required=false)]
        public string InsuranceStartTime { get; set; }

        // 终保时间
        // 格式: yyyy-MM-dd HH:mm:ss
        /// <summary>
        /// <b>Example:</b>
        /// <para>2023-04-05 12:12:23</para>
        /// </summary>
        [NameInMap("insurance_end_time")]
        [Validation(Required=false)]
        public string InsuranceEndTime { get; set; }

        // 保额 单位分
        /// <summary>
        /// <b>Example:</b>
        /// <para>1232</para>
        /// </summary>
        [NameInMap("insurance_amount")]
        [Validation(Required=false)]
        public long? InsuranceAmount { get; set; }

        // 保费 单位分
        /// <summary>
        /// <b>Example:</b>
        /// <para>12312</para>
        /// </summary>
        [NameInMap("premium")]
        [Validation(Required=false)]
        public long? Premium { get; set; }

        // riskGo分数
        /// <summary>
        /// <b>Example:</b>
        /// <para>60</para>
        /// </summary>
        [NameInMap("riskgo_score")]
        [Validation(Required=false)]
        public long? RiskgoScore { get; set; }

        // 保险详情地址
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="http://xxasd.com">http://xxasd.com</a></para>
        /// </summary>
        [NameInMap("insurance_url")]
        [Validation(Required=false)]
        public string InsuranceUrl { get; set; }

        // 投保失败的具体原因, 投保失败时返回
        /// <summary>
        /// <b>Example:</b>
        /// <para>缴费失败, 费用不足</para>
        /// </summary>
        [NameInMap("remark")]
        [Validation(Required=false)]
        public string Remark { get; set; }

        // 退保详情
        [NameInMap("insurance_cancel_record_info_list")]
        [Validation(Required=false)]
        public List<InsuranceCancelRecordInfo> InsuranceCancelRecordInfoList { get; set; }

    }

}
