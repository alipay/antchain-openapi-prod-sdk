// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    public class CommitFileRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 授权流程ID
        [NameInMap("auth_id")]
        [Validation(Required=true)]
        public string AuthId { get; set; }

        // 授权书文件ID
        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

        // 电子认证服务协议文件ID，拆分模式必填
        [NameInMap("ca_agreement_file_id")]
        [Validation(Required=false)]
        public string CaAgreementFileId { get; set; }

        // 来源租户ID，归属校验
        [NameInMap("src_tenant_id")]
        [Validation(Required=false)]
        public string SrcTenantId { get; set; }

        // 来源商户，归属校验
        [NameInMap("src_merchant_id")]
        [Validation(Required=false)]
        public string SrcMerchantId { get; set; }

    }

}
