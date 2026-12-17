// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.ATO.Models
{
    // 合同签署上下文
    public class ContractSignContext : TeaModel {
        // 合同名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>测试合同</para>
        /// </summary>
        [NameInMap("sign_flow_title")]
        [Validation(Required=true)]
        public string SignFlowTitle { get; set; }

        // 合同签署完成回跳地址
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="https://m.taobao.com/rental/confirm?orderId=2026111200012345">https://m.taobao.com/rental/confirm?orderId=2026111200012345</a></para>
        /// </summary>
        [NameInMap("signed_redirect_url")]
        [Validation(Required=false)]
        public string SignedRedirectUrl { get; set; }

        // 承租人证件类型, CRED_PSN_CH_IDCARD
        /// <summary>
        /// <b>Example:</b>
        /// <para>CRED_PSN_CH_IDCARD</para>
        /// </summary>
        [NameInMap("user_id_type")]
        [Validation(Required=true)]
        public string UserIdType { get; set; }

        // 承租人证件号
        /// <summary>
        /// <b>Example:</b>
        /// <para>362202200000000000</para>
        /// </summary>
        [NameInMap("user_id_number")]
        [Validation(Required=true)]
        public string UserIdNumber { get; set; }

        // 承租人姓名
        /// <summary>
        /// <b>Example:</b>
        /// <para>张三</para>
        /// </summary>
        [NameInMap("user_name")]
        [Validation(Required=true)]
        public string UserName { get; set; }

        // 承租人手机号
        /// <summary>
        /// <b>Example:</b>
        /// <para>13361610000</para>
        /// </summary>
        [NameInMap("user_mobile")]
        [Validation(Required=true)]
        public string UserMobile { get; set; }

        // 承租人 email
        /// <summary>
        /// <b>Example:</b>
        /// <para>justemail@email</para>
        /// </summary>
        [NameInMap("user_email")]
        [Validation(Required=false)]
        public string UserEmail { get; set; }

        // 承租人签章位标签
        /// <summary>
        /// <b>Example:</b>
        /// <para>jiafang</para>
        /// </summary>
        [NameInMap("user_tag")]
        [Validation(Required=true)]
        public string UserTag { get; set; }

        // 商户企业证件号（统一社会信用代码）
        /// <summary>
        /// <b>Example:</b>
        /// <para>91301010101010101A</para>
        /// </summary>
        [NameInMap("merchant_id_number")]
        [Validation(Required=true)]
        public string MerchantIdNumber { get; set; }

        // 商户企业签章位标签
        /// <summary>
        /// <b>Example:</b>
        /// <para>yifang</para>
        /// </summary>
        [NameInMap("merchant_tag")]
        [Validation(Required=true)]
        public string MerchantTag { get; set; }

        // 落章顺序
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("merchant_sign_order")]
        [Validation(Required=false)]
        public long? MerchantSignOrder { get; set; }

        // 商户名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>测试公司</para>
        /// </summary>
        [NameInMap("merchant_name")]
        [Validation(Required=false)]
        public string MerchantName { get; set; }

        // 三方企业信息
        /// <summary>
        /// <b>Example:</b>
        /// <para>{}</para>
        /// </summary>
        [NameInMap("third_signer")]
        [Validation(Required=false)]
        public List<ContractSignThirdSignerModel> ThirdSigner { get; set; }

        // 签署的电子合同模板信息，JSONArray格式
        // 说明：
        // templateId：配置的模板id
        // templateArgs：模板配置，其中key=模板文本域中配置的名称
        // value=需要填充的值
        // 例如：
        // 模板f28038577d664015bfc1034c4a125121中的一个文本域字段叫textA，需要替换成“测试值”，则传入
        // [{"templateId":"f28038577d664015bfc1034c4a125121","templateArgs":{"textA":"测试值"}}]
        /// <summary>
        /// <b>Example:</b>
        /// <para>[{&quot;templateId&quot;:&quot;f28038577d664015bfc1034c4a125121&quot;,&quot;templateArgs&quot;:{&quot;textA&quot;:&quot;测试值&quot;}}]</para>
        /// </summary>
        [NameInMap("template_list")]
        [Validation(Required=true)]
        public string TemplateList { get; set; }

    }

}
