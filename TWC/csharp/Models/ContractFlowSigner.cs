// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 签字人
    public class ContractFlowSigner : TeaModel {
        // 签署顺序
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("sign_order")]
        [Validation(Required=false)]
        public long? SignOrder { get; set; }

        // 签署状态, 0-待签, 1-未签, 2-已签 3-待审批 4-拒签
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("sign_status")]
        [Validation(Required=false)]
        public long? SignStatus { get; set; }

        // 签署人账号id
        /// <summary>
        /// <b>Example:</b>
        /// <para>24c93459216945468fdf1d899c521910</para>
        /// </summary>
        [NameInMap("signer_account_id")]
        [Validation(Required=false)]
        public string SignerAccountId { get; set; }

        // 签署人名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>孙中</para>
        /// </summary>
        [NameInMap("signer_name")]
        [Validation(Required=false)]
        public string SignerName { get; set; }

        // 签署人是否已实名
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("signer_real_name")]
        [Validation(Required=false)]
        public bool? SignerRealName { get; set; }

        // 签约主体的账号id（个人/企业）；如签署人本签署，则返回签署人账号id；如签署人代机构签署，则返回机构账号id
        /// <summary>
        /// <b>Example:</b>
        /// <para>2c7de24aff3340f5b944ebac49545b8e</para>
        /// </summary>
        [NameInMap("signer_authorized_account_id")]
        [Validation(Required=false)]
        public string SignerAuthorizedAccountId { get; set; }

        // 签约主体名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>深圳天谷信息科技有限公司</para>
        /// </summary>
        [NameInMap("signer_authorized_account_name")]
        [Validation(Required=false)]
        public string SignerAuthorizedAccountName { get; set; }

        // 签署主体是否已实名
        /// <summary>
        /// <b>Example:</b>
        /// <para>true, false</para>
        /// </summary>
        [NameInMap("signer_authorized_account_real_name")]
        [Validation(Required=false)]
        public bool? SignerAuthorizedAccountRealName { get; set; }

        // 签署主体类型, 0-个人, 1-机构
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("signer_authorized_account_type")]
        [Validation(Required=false)]
        public long? SignerAuthorizedAccountType { get; set; }

        // 本次签署任务对应指定的第三方业务流水号id，当存在多个第三方业务流水号id时，返回多个，并逗号隔开
        /// <summary>
        /// <b>Example:</b>
        /// 
        /// </summary>
        [NameInMap("third_order_no")]
        [Validation(Required=false)]
        public string ThirdOrderNo { get; set; }

    }

}
