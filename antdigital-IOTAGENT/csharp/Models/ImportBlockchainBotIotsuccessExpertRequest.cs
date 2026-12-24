// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.IOTAGENT.Models
{
    public class ImportBlockchainBotIotsuccessExpertRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        [NameInMap("product_instance_id")]
        [Validation(Required=false)]
        public string ProductInstanceId { get; set; }

        // 云实例ID，认证租户内归属校验
        [NameInMap("instance_id")]
        [Validation(Required=true)]
        public string InstanceId { get; set; }

        // 已确认暂存文件的fileId：先经现有 files/uploadurl 上传 ZIP、files/confirm 确认后取得
        /// <summary>
        /// <para>待上传文件</para>
        /// </summary>
        [NameInMap("fileObject")]
        [Validation(Required=false)]
        public Stream FileObject { get; set; }

        /// <summary>
        /// <para>待上传文件名</para>
        /// </summary>
        [NameInMap("fileObjectName")]
        [Validation(Required=false)]
        public string FileObjectName { get; set; }

        [NameInMap("file_id")]
        [Validation(Required=true)]
        public string FileId { get; set; }

        // 导入请求号，认证租户与目标操作内唯一；同号同摘要回原结果，同号不同摘要拒绝
        [NameInMap("request_id")]
        [Validation(Required=true)]
        public string RequestId { get; set; }

        // 更新已有专家时携带的专家插件ID
        [NameInMap("expert_id")]
        [Validation(Required=false)]
        public string ExpertId { get; set; }

        // 更新已有专家时携带的乐观修订号
        [NameInMap("expected_revision")]
        [Validation(Required=false)]
        public string ExpectedRevision { get; set; }

    }

}
