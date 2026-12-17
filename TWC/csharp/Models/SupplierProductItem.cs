// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.TWC.Models
{
    // 供应商商品信息
    public class SupplierProductItem : TeaModel {
        // 供应商名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>戴尔</para>
        /// </summary>
        [NameInMap("supplier_name")]
        [Validation(Required=false)]
        public string SupplierName { get; set; }

        // 商品型号
        /// <summary>
        /// <b>Example:</b>
        /// <para>商品型号</para>
        /// </summary>
        [NameInMap("product_model")]
        [Validation(Required=true)]
        public string ProductModel { get; set; }

        // 供应商id
        /// <summary>
        /// <b>Example:</b>
        /// <para>供应商id</para>
        /// </summary>
        [NameInMap("supplier_id")]
        [Validation(Required=false)]
        public string SupplierId { get; set; }

        // 商品唯一id
        /// <summary>
        /// <b>Example:</b>
        /// <para>2023423424</para>
        /// </summary>
        [NameInMap("product_id")]
        [Validation(Required=true)]
        public string ProductId { get; set; }

        // 3C
        /// <summary>
        /// <b>Example:</b>
        /// <para>一级类目</para>
        /// </summary>
        [NameInMap("main_class")]
        [Validation(Required=true)]
        public string MainClass { get; set; }

        // 预计发货量
        /// <summary>
        /// <b>Example:</b>
        /// <para>100</para>
        /// </summary>
        [NameInMap("estimated_shipment")]
        [Validation(Required=false)]
        public long? EstimatedShipment { get; set; }

        // 二级类目
        /// <summary>
        /// <b>Example:</b>
        /// <para>3C_pc</para>
        /// </summary>
        [NameInMap("sub_class")]
        [Validation(Required=true)]
        public string SubClass { get; set; }

        // 商品详情
        /// <summary>
        /// <b>Example:</b>
        /// <para>商品详情</para>
        /// </summary>
        [NameInMap("product_detail_info")]
        [Validation(Required=true)]
        public string ProductDetailInfo { get; set; }

        // 商品品牌
        /// <summary>
        /// <b>Example:</b>
        /// <para>商品品牌</para>
        /// </summary>
        [NameInMap("product_brand")]
        [Validation(Required=true)]
        public string ProductBrand { get; set; }

        // 商品来源
        /// <summary>
        /// <b>Example:</b>
        /// <para>1</para>
        /// </summary>
        [NameInMap("product_origin")]
        [Validation(Required=true)]
        public long? ProductOrigin { get; set; }

        // 商品名称
        /// <summary>
        /// <b>Example:</b>
        /// <para>商品名称</para>
        /// </summary>
        [NameInMap("product_name")]
        [Validation(Required=true)]
        public string ProductName { get; set; }

        // 商品版本
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("product_version")]
        [Validation(Required=true)]
        public long? ProductVersion { get; set; }

        // 商品安装费用
        /// <summary>
        /// <b>Example:</b>
        /// <para>100</para>
        /// </summary>
        [NameInMap("install_price")]
        [Validation(Required=false)]
        public long? InstallPrice { get; set; }

        // 实际库存
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("real_stock")]
        [Validation(Required=false)]
        public long? RealStock { get; set; }

        // 保证金
        /// <summary>
        /// <b>Example:</b>
        /// <para>0</para>
        /// </summary>
        [NameInMap("deposit_price")]
        [Validation(Required=false)]
        public long? DepositPrice { get; set; }

        // 商品url
        /// <summary>
        /// <b>Example:</b>
        /// <para><a href="http://www.product.url">http://www.product.url</a></para>
        /// </summary>
        [NameInMap("product_url")]
        [Validation(Required=false)]
        public string ProductUrl { get; set; }

        // 官网价
        /// <summary>
        /// <b>Example:</b>
        /// <para>1000</para>
        /// </summary>
        [NameInMap("product_price")]
        [Validation(Required=true)]
        public long? ProductPrice { get; set; }

        // 商品预留字段
        /// <summary>
        /// <b>Example:</b>
        /// <para>{}</para>
        /// </summary>
        [NameInMap("extra_info")]
        [Validation(Required=false)]
        public string ExtraInfo { get; set; }

    }

}
