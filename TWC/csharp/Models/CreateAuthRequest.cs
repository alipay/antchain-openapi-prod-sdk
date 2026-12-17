// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class CreateAuthRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 机构账号ID，ATO 路径可不传（由来源商户建号解析）
        [NameInMap("organization_id")]
        [Validation(Required=false)]
        public string OrganizationId { get; set; }

        // 企业名称
        [NameInMap("name")]
        [Validation(Required=true)]
        public string Name { get; set; }

        // 统一社会信用代码
        [NameInMap("id_number")]
        [Validation(Required=true)]
        public string IdNumber { get; set; }

        // 法定代表人姓名，RSA解密后明文传入
        [NameInMap("legal_person")]
        [Validation(Required=false)]
        public string LegalPerson { get; set; }

        // 法定代表人证件号，RSA解密后明文传入
        [NameInMap("legal_person_id")]
        [Validation(Required=false)]
        public string LegalPersonId { get; set; }

        // 授权方式：ONLINE、OFFLINE
        [NameInMap("authorized_way")]
        [Validation(Required=true)]
        public string AuthorizedWay { get; set; }

        // 签署完成跳转地址，仅 ONLINE 生效
        [NameInMap("return_url")]
        [Validation(Required=false)]
        public string ReturnUrl { get; set; }

        // 经办人实名流程ID，OFFLINE 时必填
        [NameInMap("user_flowid")]
        [Validation(Required=false)]
        public string UserFlowid { get; set; }

        // 来源租户ID，ATO 路径必填，TWC 直连留空
        [NameInMap("src_tenant_id")]
        [Validation(Required=false)]
        public string SrcTenantId { get; set; }

        // 来源商户统一社会信用代码，ATO 路径必填，TWC 直连留空
        [NameInMap("src_merchant_id")]
        [Validation(Required=false)]
        public string SrcMerchantId { get; set; }

    }

}
