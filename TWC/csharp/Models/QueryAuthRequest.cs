// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class QueryAuthRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 授权流程ID
        [NameInMap("auth_id")]
        [Validation(Required=false)]
        public string AuthId { get; set; }

        // 机构账号ID，auth_id 为空时必传
        [NameInMap("organization_id")]
        [Validation(Required=false)]
        public string OrganizationId { get; set; }

        // 企业名称
        [NameInMap("name")]
        [Validation(Required=false)]
        public string Name { get; set; }

        // 统一社会信用代码
        [NameInMap("id_number")]
        [Validation(Required=false)]
        public string IdNumber { get; set; }

        // 法定代表人姓名
        [NameInMap("legal_person")]
        [Validation(Required=false)]
        public string LegalPerson { get; set; }

        // 法定代表人证件号
        [NameInMap("legal_person_id")]
        [Validation(Required=false)]
        public string LegalPersonId { get; set; }

        // 来源租户ID，ATO 路径必填
        [NameInMap("src_tenant_id")]
        [Validation(Required=false)]
        public string SrcTenantId { get; set; }

        // 来源商户统一社会信用代码，ATO 路径必填
        [NameInMap("src_merchant_id")]
        [Validation(Required=false)]
        public string SrcMerchantId { get; set; }

    }

}
