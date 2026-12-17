// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class QueryContractCompanyfourmetacheckRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 企业名称
        [NameInMap("company_cert_name")]
        [Validation(Required=true)]
        public string CompanyCertName { get; set; }

        // 企业证件号码
        [NameInMap("company_cert_no")]
        [Validation(Required=true)]
        public string CompanyCertNo { get; set; }

        // 认证类型:ENTERPRISE-企业, PERSON-个人
        [NameInMap("certify_type")]
        [Validation(Required=false)]
        public string CertifyType { get; set; }

        // 企业证件号码类型:统一社会信用代码:CRED_ORG_USCC,PERSON_CERT_TYPE:CRED_PSN_CH_IDCARD
        [NameInMap("company_cert_type")]
        [Validation(Required=true)]
        public string CompanyCertType { get; set; }

        // 企业法人名称
        [NameInMap("legal_person_cert_name")]
        [Validation(Required=true)]
        public string LegalPersonCertName { get; set; }

        // 企业法人证件号
        [NameInMap("legal_person_cert_no")]
        [Validation(Required=true)]
        public string LegalPersonCertNo { get; set; }

        // 企业法人证件类型:RESIDENT:居民身份证号,PASSPORT:护照,MILITARY:军官证
        [NameInMap("legal_person_cert_type")]
        [Validation(Required=true)]
        public string LegalPersonCertType { get; set; }

    }

}
