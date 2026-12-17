// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class CreateSilentauthAuthRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 企业统一社会信用代码
        [NameInMap("merchant_id")]
        [Validation(Required=true)]
        public string MerchantId { get; set; }

        // 企业名称，须与工商登记一致
        [NameInMap("merchant_name")]
        [Validation(Required=true)]
        public string MerchantName { get; set; }

        // 法定代表人姓名，RSA公钥加密传输
        [NameInMap("merchant_legal_name")]
        [Validation(Required=true)]
        public string MerchantLegalName { get; set; }

        // 法定代表人证件号，RSA公钥加密传输
        [NameInMap("merchant_legal_id_number")]
        [Validation(Required=true)]
        public string MerchantLegalIdNumber { get; set; }

        // 授权方式：ONLINE线上电子签署、OFFLINE线下盖章回传
        [NameInMap("authorized_way")]
        [Validation(Required=true)]
        public string AuthorizedWay { get; set; }

        // 签署完成后的跳转地址，仅ONLINE生效
        [NameInMap("return_url")]
        [Validation(Required=false)]
        public string ReturnUrl { get; set; }

        // 经办人实名认证流程ID，OFFLINE必填
        [NameInMap("user_flow_id")]
        [Validation(Required=false)]
        public string UserFlowId { get; set; }

        // 经办人手机号,如果创建的账号没有预留手机号的话,则必填,如果预留了,可不填
        [NameInMap("mobile")]
        [Validation(Required=false)]
        public string Mobile { get; set; }

    }

}
