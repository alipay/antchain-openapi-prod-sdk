// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 存证关联实体（个人/企业）的身份识别信息
    public class NotaryUser : TeaModel {
        // 用户类型，PERSON或者ENTERPRISE
        /// <summary>
        /// <b>Example:</b>
        /// <para>PERSON</para>
        /// </summary>
        [NameInMap("user_type")]
        [Validation(Required=true)]
        public string UserType { get; set; }

        // 证件类型
        // ● 个人：支持身份证IDENTITY_CARD
        // ● 企业：支持UNIFIED_SOCIAL_CREDIT_CODE（统一社会信用代码）和ENTERPRISE_REGISTERED_NUMBER（企业工商注册号）
        /// <summary>
        /// <b>Example:</b>
        /// <para>IDENTITY_CARD</para>
        /// </summary>
        [NameInMap("cert_type")]
        [Validation(Required=true)]
        public string CertType { get; set; }

        // 证件用户名称
        // ● 个人：身份证姓名
        // ● 企业：企业名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>小王</para>
        /// </summary>
        [NameInMap("cert_name")]
        [Validation(Required=true)]
        public string CertName { get; set; }

        // 证件号
        // ● 个人：身份证号
        // ● 企业：社会统一信用代码或企业工商注册号，与证件类型保持一致即可
        /// <summary>
        /// <b>Example:</b>
        /// <para>12332112312312</para>
        /// </summary>
        [NameInMap("cert_no")]
        [Validation(Required=true)]
        public string CertNo { get; set; }

        // 个人必填，用户手机号码
        /// <summary>
        /// <b>Example:</b>
        /// <para>18811111111</para>
        /// </summary>
        [NameInMap("person_mobile_no")]
        [Validation(Required=false)]
        public string PersonMobileNo { get; set; }

        // 企业选填，法人证件类型，仅支持身份证，IDENTITY_CARD
        /// <summary>
        /// <b>Example:</b>
        /// <para>IDENTITY_CARD</para>
        /// </summary>
        [NameInMap("legal_person_cert_type")]
        [Validation(Required=false)]
        public string LegalPersonCertType { get; set; }

        // 企业选填，法人身份证姓名
        /// <summary>
        /// <b>Example:</b>
        /// <para>小李</para>
        /// </summary>
        [NameInMap("legal_person_cert_name")]
        [Validation(Required=false)]
        public string LegalPersonCertName { get; set; }

        // 企业选填，法人身份证号
        /// <summary>
        /// <b>Example:</b>
        /// <para>123123321123</para>
        /// </summary>
        [NameInMap("legal_person_cert_no")]
        [Validation(Required=false)]
        public string LegalPersonCertNo { get; set; }

        // 企业选填，法人手机号
        /// <summary>
        /// <b>Example:</b>
        /// <para>18811111111</para>
        /// </summary>
        [NameInMap("legal_person_mobile_no")]
        [Validation(Required=false)]
        public string LegalPersonMobileNo { get; set; }

        // 扩展属性
        /// <summary>
        /// <b>Example:</b>
        /// <para>{&quot;key&quot;:&quot;value&quot;}</para>
        /// </summary>
        [NameInMap("properties")]
        [Validation(Required=false)]
        public string Properties { get; set; }

    }

}
