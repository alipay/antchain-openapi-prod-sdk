// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    public class RecordquerySilentauthAuthRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 企业统一社会信用代码（企业四要素）
        [NameInMap("merchant_id")]
        [Validation(Required=false)]
        public string MerchantId { get; set; }

        // 企业名称，须与工商登记一致（企业四要素）
        [NameInMap("merchant_name")]
        [Validation(Required=false)]
        public string MerchantName { get; set; }

        // 法定代表人姓名，RSA公钥加密传输（企业四要素）
        [NameInMap("merchant_legal_name")]
        [Validation(Required=false)]
        public string MerchantLegalName { get; set; }

        // 法定代表人证件号，RSA公钥加密传输（企业四要素）
        [NameInMap("merchant_legal_id_number")]
        [Validation(Required=false)]
        public string MerchantLegalIdNumber { get; set; }

        // 授权流程ID，与四要素二选一；传入时查询该授权流程的状态与效期
        [NameInMap("auth_id")]
        [Validation(Required=false)]
        public string AuthId { get; set; }

    }

}
